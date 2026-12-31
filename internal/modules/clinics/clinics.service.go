package clinics

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/clinics/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/clinics/repository"
	"github.com/Adeyod/medicare-backend/internal/modules/clinics/schema"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClinicsService struct {
	repository *repository.ClinicRepository
}

func NewClinicsService(
	clinicRepository *repository.ClinicRepository,
) *ClinicsService {
	return &ClinicsService{
		repository: clinicRepository,
	}
}

func normalizeSlug(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))

	regex := regexp.MustCompile(`[^a-z0-9]+`)
	value = regex.ReplaceAllString(value, "-")

	return strings.Trim(value, "-")
}

func validAppointmentType(value schema.AppointmentType) bool {
	return value == schema.InPersonAppointment || value == schema.OnlineAppointment
}

func validBusinessType(value schema.BusinessType) bool {
	switch value {
	case schema.ClinicBusiness,
		schema.DentalBusiness,
		schema.SpaBusiness,
		schema.HospitalBusiness,
		schema.WellnessBusiness,
		schema.OtherBusiness:
		return true
	default:
		return false

	}
}

func validateAppointmentTypes(supported []schema.AppointmentType, defaultType schema.AppointmentType) error {
	if len(supported) == 0 {
		return apperrors.BadRequest("At least one appointment type must be supported.")
	}

	defaultFound := false

	seen := make(map[schema.AppointmentType]bool)

	for _, appointmentType := range supported {
		if !validAppointmentType(appointmentType) {
			return apperrors.BadRequest("Unsupported appointment type.")
		}
		if seen[appointmentType] {
			return apperrors.BadRequest("Duplicate appointment types are not allowed.")
		}

		seen[appointmentType] = true

		if appointmentType == defaultType {
			defaultFound = true
		}
	}

	if !defaultFound {
		return apperrors.BadRequest("Dafault appointment type must be included in supported appointment types.")
	}

	return nil
}

func DefaultBookingSettings() schema.BookingSettings {
	return schema.BookingSettings{
		AllowGuestBooking:          true,
		RequireEmailVerification:   false,
		RequirePhoneVerification:   false,
		AppointmentDurationMinutes: 30,
		WeeklySchedule: schema.WeeklySchedule{
			Monday:    schema.DaySchedule{IsOpen: false},
			Tuesday:   schema.DaySchedule{IsOpen: false},
			Wednesday: schema.DaySchedule{IsOpen: false},
			Thursday:  schema.DaySchedule{IsOpen: false},
			Friday:    schema.DaySchedule{IsOpen: false},
			Saturday:  schema.DaySchedule{IsOpen: false},
			Sunday:    schema.DaySchedule{IsOpen: false},
		},
	}
}

func validateDaySchedule(dayName string, schedule schema.DaySchedule) (schema.DaySchedule, error) {
	schedule.OpenTime = strings.TrimSpace(schedule.OpenTime)
	schedule.CloseTime = strings.TrimSpace(schedule.CloseTime)

	if !schedule.IsOpen {
		schedule.OpenTime = ""
		schedule.CloseTime = ""
		return schedule, nil
	}

	if schedule.OpenTime == "" || schedule.CloseTime == "" {
		return schema.DaySchedule{}, apperrors.BadRequest(
			dayName + " must have both opening and closing times.",
		)
	}

	openTime, err := time.Parse("15:04", schedule.OpenTime)
	if err != nil {
		return schema.DaySchedule{}, apperrors.BadRequest(
			dayName + " opening time must use HH:mm format.",
		)
	}

	closeTime, err := time.Parse("15:04", schedule.CloseTime)
	if err != nil {
		return schema.DaySchedule{}, apperrors.BadRequest(
			dayName + " closing time must use HH:mm format",
		)
	}

	if !closeTime.After(openTime) {
		return schema.DaySchedule{}, apperrors.BadRequest(
			dayName + " closing time must be later than opening time.",
		)
	}

	return schedule, nil
}

func validateBookingSettings(settings schema.BookingSettings) (schema.BookingSettings, error) {
	if settings.AppointmentDurationMinutes == 0 {
		settings.AppointmentDurationMinutes = 30
	}

	if settings.AppointmentDurationMinutes < 15 || settings.AppointmentDurationMinutes > 240 {
		return schema.BookingSettings{}, apperrors.BadRequest(
			"Appointment duration must be between 15 and 240 minutes",
		)
	}

	var err error

	settings.WeeklySchedule.Monday, err = validateDaySchedule(
		"Monday", settings.WeeklySchedule.Monday,
	)
	if err != nil {
		return schema.BookingSettings{}, err
	}

	settings.WeeklySchedule.Tuesday, err = validateDaySchedule(
		"Tuesday", settings.WeeklySchedule.Tuesday,
	)
	if err != nil {
		return schema.BookingSettings{}, err
	}

	settings.WeeklySchedule.Wednesday, err = validateDaySchedule(
		"Wednesday", settings.WeeklySchedule.Wednesday,
	)
	if err != nil {
		return schema.BookingSettings{}, err
	}

	settings.WeeklySchedule.Thursday, err = validateDaySchedule(
		"Thursday", settings.WeeklySchedule.Thursday,
	)
	if err != nil {
		return schema.BookingSettings{}, err
	}

	settings.WeeklySchedule.Friday, err = validateDaySchedule(
		"Friday", settings.WeeklySchedule.Friday,
	)
	if err != nil {
		return schema.BookingSettings{}, err
	}

	settings.WeeklySchedule.Saturday, err = validateDaySchedule(
		"Saturday", settings.WeeklySchedule.Saturday,
	)
	if err != nil {
		return schema.BookingSettings{}, err
	}

	settings.WeeklySchedule.Sunday, err = validateDaySchedule(
		"Sunday", settings.WeeklySchedule.Sunday,
	)
	if err != nil {
		return schema.BookingSettings{}, err
	}

	return settings, nil
}

func (service *ClinicsService) generateUniqueSlug(ctx context.Context, name string) (string, error) {
	baseSlug := normalizeSlug(name)

	if baseSlug == "" {
		return "", apperrors.BadRequest("Clinic name cannot generate a valid slug")
	}

	exists, err := service.repository.SlugExists(ctx, baseSlug)

	if err != nil {
		return "", err
	}

	if !exists {
		return baseSlug, nil
	}

	for attempt := 0; attempt < 5; attempt++ {
		slug := baseSlug + "-" + time.Now().UTC().Format("20060102150405") + "-" + strings.ToLower(bson.NewObjectID().Hex()[18:])

		exists, err := service.repository.SlugExists(ctx, slug)

		if err != nil {
			return "", err
		}

		if !exists {
			return slug, nil
		}
	}

	return "", apperrors.Conflict("Unable to generate unique clinic URL. Please try again")
}

func (service *ClinicsService) Create(ctx context.Context, ownerID bson.ObjectID, input dto.CreateClinicDto) (*schema.Clinic, error) {
	if ownerID.IsZero() {
		return nil, apperrors.Unauthorized("Authentication is required.")
	}

	name := strings.TrimSpace(input.Name)

	if len(name) < 2 || len(name) > 120 {
		return nil, apperrors.BadRequest(
			"Clinic name must contain between 2 and 120 characters",
		)
	}

	if !validBusinessType(input.BusinessType) {
		return nil, apperrors.BadRequest("Invalid clinic business type.")
	}

	timezone := strings.TrimSpace(input.Timezone)

	if _, err := time.LoadLocation(timezone); err != nil {
		return nil, apperrors.BadRequest("Invalid timezone. Use a valid IANA timezone.")
	}

	if err := validateAppointmentTypes(
		input.SupportedAppointmentTypes, input.DefaultAppointmentType,
	); err != nil {
		return nil, err
	}

	bookingSettings := DefaultBookingSettings()

	if input.BookingSettings != nil {
		bookingSettings = *input.BookingSettings
	}

	bookingSettings, err := validateBookingSettings(bookingSettings)
	if err != nil {
		return nil, err
	}

	slug, err := service.generateUniqueSlug(ctx, name)

	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	// bookingSettings := schema.BookingSettings{
	// 	AllowGuestBooking: true,
	// }

	// if input.BookingSettings != nil {
	// 	bookingSettings = *input.BookingSettings
	// }

	clinic := &schema.Clinic{
		ID:                        bson.NewObjectID(),
		Name:                      name,
		Slug:                      slug,
		BusinessType:              input.BusinessType,
		OwnerID:                   ownerID,
		Timezone:                  timezone,
		DefaultAppointmentType:    input.DefaultAppointmentType,
		SupportedAppointmentTypes: input.SupportedAppointmentTypes,
		BookingSettings:           bookingSettings,
		Status:                    schema.ClinicPending,
		CreatedAt:                 now,
		UpdatedAt:                 now,
	}

	createdClinic, err := service.repository.Create(ctx, clinic)

	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil, apperrors.Conflict(
				"A clinic with this URL already exists.",
			)
		}

		return nil, err
	}

	return createdClinic, nil
}

func (service *ClinicsService) FindByID(ctx context.Context, clinicID bson.ObjectID, ownerID bson.ObjectID) (*schema.Clinic, error) {
	clinic, err := service.repository.FindByID(ctx, clinicID)

	if err != nil {
		fmt.Printf("I am running the error here.....")
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Clinic not found.")
		}

		return nil, err
	}

	if clinic.OwnerID != ownerID {
		return nil, apperrors.NotFound("Clinic not found")
	}

	return clinic, nil
}

func (service *ClinicsService) FindMyClinics(ctx context.Context, ownerID bson.ObjectID, page int, limit int, searchParams string) (*dto.ClinicListResponse, error) {
	if ownerID.IsZero() {
		return nil, apperrors.Unauthorized("Authentication is required.")
	}

	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	clinics, total, err := service.repository.FindByOwnerID(ctx, ownerID, page, limit, searchParams)

	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.ClinicListResponse{
		Clinics: clinics,
		Pagination: dto.PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (service *ClinicsService) Update(ctx context.Context, clinicID bson.ObjectID, ownerID bson.ObjectID, input dto.UpdateClinicDto) (*schema.Clinic, error) {
	clinic, err := service.FindByID(
		ctx, clinicID, ownerID,
	)

	if err != nil {
		return nil, err
	}

	updateFields := bson.M{}

	name := clinic.Name
	// businessType := clinic.BusinessType
	// timezone := clinic.Timezone
	defaultAppointmentType := clinic.DefaultAppointmentType
	supportedAppointmentTypes := clinic.SupportedAppointmentTypes

	if input.Name != nil {
		name = strings.TrimSpace(*input.Name)

		if len(name) < 2 || len(name) > 120 {
			return nil, apperrors.BadRequest("Clinic name must contain between 2 and 120 characters.")
		}

		updateFields["name"] = name
	}

	if input.BusinessType != nil {
		if !validBusinessType(*input.BusinessType) {
			return nil, apperrors.BadRequest("Invalid clinic husiness type.")
		}

		updateFields["businessType"] = *input.BusinessType
	}

	if input.Timezone != nil {
		timezone := strings.TrimSpace(*input.Timezone)

		if _, err := time.LoadLocation(timezone); err != nil {
			return nil, apperrors.BadRequest("Invalid timezone. Use a valid IANA timezone.")
		}

		updateFields["timezone"] = timezone
	}

	if input.DefaultAppointmentType != nil {
		defaultAppointmentType = *input.DefaultAppointmentType
		updateFields["defaultAppointmentType"] = defaultAppointmentType
	}

	if input.SupportedAppointmentTypes != nil {
		supportedAppointmentTypes = *input.SupportedAppointmentTypes
		updateFields["supportedAppointmentTypes"] = supportedAppointmentTypes
	}

	if err := validateAppointmentTypes(
		supportedAppointmentTypes,
		defaultAppointmentType,
	); err != nil {
		return nil, err
	}

	if input.BookingSettings != nil {
		bookingSettings, err := validateBookingSettings(*input.BookingSettings)
		if err != nil {
			return nil, err
		}

		updateFields["bookingSettings"] = bookingSettings
	}

	if len(updateFields) == 0 {
		return nil, apperrors.BadRequest(
			"No fields were provided for update.",
		)
	}

	updateFields["updatedAt"] = time.Now().UTC()

	updatedClinic, err := service.repository.Update(
		ctx, clinicID, bson.M{
			"$set": updateFields,
		},
	)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Clinic not found")
		}

		return nil, err
	}

	return updatedClinic, nil
}

func (service *ClinicsService) Delete(ctx context.Context, clinicID bson.ObjectID, ownerID bson.ObjectID) error {
	_, err := service.FindByID(ctx, clinicID, ownerID)

	if err != nil {
		return err
	}

	err = service.repository.SoftDelete(ctx, clinicID)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return apperrors.NotFound("Clinic not found.")
		}

		return err
	}

	return nil
}

func (service *ClinicsService) FindActiveByID(ctx context.Context, clinicID bson.ObjectID) (*schema.Clinic, error) {

	clinic, err := service.repository.FindByID(ctx, clinicID)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Clinic not found.")
		}

		return nil, err
	}

	if clinic.Status != schema.ClinicActive {
		return nil, apperrors.NotFound("Clinic not found.")
	}

	return clinic, nil
}

func (service *ClinicsService) FindAllByOwnerID(ctx context.Context, ownerID bson.ObjectID) ([]schema.Clinic, error) {
	return service.repository.FIndAllByOwnerID(ctx, ownerID)
}

func (service *ClinicsService) FindByIDs(ctx context.Context, clinicIDs []bson.ObjectID) ([]schema.Clinic, error) {
	return service.repository.FindByIDs(ctx, clinicIDs)
}
