package clinicservices

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/clinic-services/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-services/repository"
	schema "github.com/Adeyod/medicare-backend/internal/modules/clinic-services/schema"
	clinics "github.com/Adeyod/medicare-backend/internal/modules/clinics"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClinicServicesService struct {
	repository     *repository.ClinicServiceRepository
	clinicsService *clinics.ClinicsService
}

func NewClinicServicesService(
	serviceRepository *repository.ClinicServiceRepository,
	clinicsService *clinics.ClinicsService,
) *ClinicServicesService {
	return &ClinicServicesService{
		repository:     serviceRepository,
		clinicsService: clinicsService,
	}
}

func (service *ClinicServicesService) validateClinic(
	ctx context.Context,
	clinicID bson.ObjectID,
) error {
	if clinicID.IsZero() {
		return apperrors.BadRequest("Invalid clinic ID")
	}

	_, err := service.clinicsService.FindActiveByID(ctx, clinicID)

	return err
}

func compactStrings(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]bool)

	for _, value := range values {
		value = strings.TrimSpace(value)
		key := strings.ToLower(value)

		if value == "" || seen[key] {
			continue
		}

		seen[key] = true
		result = append(result, value)
	}

	return result
}

func validAppointmentTypes(values []string) bool {
	if len(values) == 0 {
		return false
	}

	for _, value := range values {
		switch strings.ToUpper(strings.TrimSpace(value)) {
		case "IN_PERSON", "ONLINE":
		default:
			return false
		}
	}

	return true
}

func normalizeAppointmentTypes(values []string) []string {
	result := make([]string, 0, len(values))

	for _, value := range values {
		value = strings.ToUpper(strings.TrimSpace(value))
		result = append(result, value)
	}

	return compactStrings(result)
}

func validateServiceFields(
	specializations []string,
	appointmentTypes []string,
	duration int,
	fee float64,
	currency string,
) error {
	if len(specializations) == 0 {
		return apperrors.BadRequest("At least one required specialization must be provided.")
	}

	if !validAppointmentTypes(appointmentTypes) {
		return apperrors.BadRequest("Supported appointment types must contain IN_PERSON or ONLINE.")
	}

	if duration < 5 || duration > 480 {
		return apperrors.BadRequest("Appointment duration must be between 5 and 480 minutes.")
	}

	if fee < 0 {
		return apperrors.BadRequest("Consultation fee cannot be negative.")
	}

	return nil
}

func (service *ClinicServicesService) CreateClinicService(
	ctx context.Context,
	clinicID bson.ObjectID,
	createdBy bson.ObjectID,
	input dto.CreateClinicServiceDto,
) (*schema.ClinicService, error) {
	if err := service.validateClinic(ctx, clinicID); err != nil {
		return nil, err
	}

	if createdBy.IsZero() {
		return nil, apperrors.BadRequest("Authentication is required.")
	}

	name := strings.TrimSpace(input.Name)
	description := strings.TrimSpace(input.Description)
	specializations := compactStrings(input.RequiredSpecializations)
	appointmentTypes := normalizeAppointmentTypes(input.SupportedAppointmentTypes)
	currency := strings.ToUpper(input.Currency)

	if len(name) < 2 || len(name) > 120 {
		return nil, apperrors.BadRequest("Service name must contain between 2 and 120 characters.")
	}

	if len(description) < 5 || len(description) > 2000 {
		return nil, apperrors.BadRequest("Service description must contain between 5 and 2000 characters.")
	}

	if err := validateServiceFields(
		specializations, appointmentTypes, input.DurationMinutes, input.ConsultationFee, currency,
	); err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	bufferMinutes := 15

	if input.BufferMinutes != nil {
		bufferMinutes = *input.BufferMinutes
	}

	if bufferMinutes < 0 || bufferMinutes > 120 {
		return nil, apperrors.BadRequest("Buffer time must be between 0 and 120 minutes.")
	}

	clinicService := &schema.ClinicService{
		ID:                        bson.NewObjectID(),
		ClinicID:                  clinicID,
		Name:                      name,
		Description:               description,
		RequiredSpecializations:   specializations,
		BufferMinutes: bufferMinutes,
		SupportedAppointmentTypes: appointmentTypes,
		DurationMinutes:           input.DurationMinutes,
		ConsultationFee:           input.ConsultationFee,
		Currency:                  currency,
		IsActive:                  true,
		CreatedBy:                 createdBy,
		CreatedAt:                 now,
		UpdatedAt:                 now,
	}

	return service.repository.Create(ctx, clinicService)

}

func (service *ClinicServicesService) FindClinicServiceByServiceID(
	ctx context.Context,
	clinicID bson.ObjectID,
	serviceID bson.ObjectID,
) (*schema.ClinicService, error) {
	if err := service.validateClinic(ctx, clinicID); err != nil {
		return nil, err
	}

	if serviceID.IsZero() {
		return nil, apperrors.BadRequest("Invalid clinic service ID")
	}

	result, err := service.repository.FindByID(ctx, clinicID, serviceID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Clinic service not found.")
		}
		return nil, err
	}

	return result, nil
}
func (service *ClinicServicesService) FindActiveClinicServiceByServiceID(
	ctx context.Context,
	clinicID bson.ObjectID,
	serviceID bson.ObjectID,
) (*schema.ClinicService, error) {
	if err := service.validateClinic(ctx, clinicID); err != nil {
		return nil, err
	}

	if serviceID.IsZero() {
		return nil, apperrors.BadRequest("Invalid clinic service ID")
	}

	result, err := service.repository.FindActiveByID(ctx, clinicID, serviceID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Clinic service not found.")
		}
		return nil, err
	}

	return result, nil
}

func (service *ClinicServicesService) FindClinicServicesByClinicID(
	ctx context.Context,
	clinicID bson.ObjectID,
	page int,
	limit int,
) ([]schema.ClinicService, int64, error) {
	if err := service.validateClinic(ctx, clinicID); err != nil {
		return nil, 0, err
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

	return service.repository.FindByClinicID(ctx, clinicID, page, limit)
}

func (service *ClinicServicesService) FindActiveClinicServiceByClinicID(
	ctx context.Context,
	clinicID bson.ObjectID,
	page int,
	limit int,
) ([]schema.ClinicService, error) {
	if err := service.validateClinic(ctx, clinicID); err != nil {
		return nil, err
	}

	return service.repository.FindActiveByClinicID(ctx, clinicID)
}

func (service *ClinicServicesService) UpdateClinicService(
	ctx context.Context,
	clinicID bson.ObjectID,
	serviceID bson.ObjectID,
	input dto.UpdateClinicServiceDto,
) (*schema.ClinicService, error) {
	if err := service.validateClinic(ctx, clinicID); err != nil {
		return nil, err
	}

	fields := bson.M{}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if len(name) < 2 || len(name) > 120 {
			return nil, apperrors.BadRequest("Service name must contain between 2 and 120 characters.")
		}
		fields["name"] = name
	}

	if input.Description != nil {
		description := strings.TrimSpace(*input.Description)
		if len(description) < 5 || len(description) > 2000 {
			return nil, apperrors.BadRequest("Service description must contain between 5 and 2000 characters.")
		}
		fields["description"] = description
	}

	if input.RequiredSpecializations != nil {
		specializations := compactStrings(*input.RequiredSpecializations)
		if len(specializations) == 0 {
			return nil, apperrors.BadRequest("At least one required specialization must be provided.")
		}
		fields["requiredSpecializations"] = specializations
	}

	if input.BufferMinutes != nil {
    if *input.BufferMinutes < 0 || *input.BufferMinutes > 120 {
        return nil, apperrors.BadRequest(
            "Buffer time must be between 0 and 120 minutes.",
        )
    }

    fields["bufferMinutes"] = *input.BufferMinutes
}

	if input.SupportedAppointmentTypes != nil {
		types := normalizeAppointmentTypes(*input.SupportedAppointmentTypes)
		if !validAppointmentTypes(types) {
			return nil, apperrors.BadRequest("Supported appointment types must contain IN_PERSON or ONLINE")
		}

		fields["supportedAppointmentTypes"] = types
	}

	if input.DurationMinutes != nil {
		if *input.DurationMinutes < 5 || *input.DurationMinutes > 480 {
			return nil, apperrors.BadRequest("Appointment duratiion must be between 5 and 480 minutes.")
		}

		fields["durationMinutes"] = *input.DurationMinutes
	}

	if input.ConsultationFee != nil {
		if *input.ConsultationFee < 0 {
			return nil, apperrors.BadRequest("Consultation fee cannot be negative.")
		}

		fields["consultationFee"] = *input.ConsultationFee
	}

	if input.Currency != nil {
		currency := strings.ToUpper(strings.TrimSpace(*input.Currency))
		if len(currency) != 3 {
			return nil, apperrors.BadRequest("Currency must be a three-letter currency code.")
		}

		fields["currency"] = currency
	}

	if len(fields) == 0 {
		return nil, apperrors.BadRequest("No fields were provided for update.")
	}

	now := time.Now().UTC()

	fields["updatedAt"] = now

	updated, err := service.repository.Update(ctx, clinicID, serviceID, bson.M{
		"$set": fields,
	})
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Clinic service not found")
		}
		return nil, err
	}

	return updated, nil
}

func (service *ClinicServicesService) UpdateClinicServiceStatus(
	ctx context.Context,
	clinicID bson.ObjectID,
	serviceID bson.ObjectID,
	isActive bool,
) (*schema.ClinicService, error) {
	if _, err := service.FindClinicServiceByServiceID(ctx, clinicID, serviceID); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	update := bson.M{
		"$set": bson.M{
			"isActive":  isActive,
			"updatedAt": now,
		},
	}

	updated, err := service.repository.Update(
		ctx, clinicID, serviceID, update,
	)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("Clinic service not found.")
		}
		return nil, err
	}

	return updated, nil
}

func (service *ClinicServicesService) DeleteClinicService(
	ctx context.Context,
	clinicID bson.ObjectID,
	serviceID bson.ObjectID,
) error {
	if _, err := service.FindClinicServiceByServiceID(ctx, clinicID, serviceID); err != nil {
		return err
	}

	err := service.repository.SoftDelete(ctx, clinicID, serviceID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return apperrors.NotFound("Clinic service not found.")
		}

		return err
	}

	return nil
}
