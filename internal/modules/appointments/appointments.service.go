package appointments

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/appointments/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/appointments/repository"
	"github.com/Adeyod/medicare-backend/internal/modules/appointments/schema"
	clinicmemberships "github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships"
	membershipschema "github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships/schema"
	clinicpatients "github.com/Adeyod/medicare-backend/internal/modules/clinic-patients"
	patientdto "github.com/Adeyod/medicare-backend/internal/modules/clinic-patients/dto"
	clinicpatientschema "github.com/Adeyod/medicare-backend/internal/modules/clinic-patients/schema"
	clinicservices "github.com/Adeyod/medicare-backend/internal/modules/clinic-services"
	clinics "github.com/Adeyod/medicare-backend/internal/modules/clinics"
	clinicschema "github.com/Adeyod/medicare-backend/internal/modules/clinics/schema"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type AppointmentService struct {
	repository              *repository.AppointmentRepository
	clinicsService          *clinics.ClinicsService
	clinicPatientsService   *clinicpatients.ClinicPatientsService
	clinicMembershipService *clinicmemberships.ClinicMembershipService
	clinicServicesService   *clinicservices.ClinicServicesService
}

func NewAppointmentService(
	appointmentRepository *repository.AppointmentRepository,
	clinicsService *clinics.ClinicsService,
	clinicsPatientsService *clinicpatients.ClinicPatientsService,
	clinicMembershipService *clinicmemberships.ClinicMembershipService,
	clinicServicesService *clinicservices.ClinicServicesService,
) *AppointmentService {
	return &AppointmentService{
		repository:              appointmentRepository,
		clinicsService:          clinicsService,
		clinicPatientsService:   clinicsPatientsService,
		clinicMembershipService: clinicMembershipService,
		clinicServicesService:   clinicServicesService,
	}
}

func getDaySchedule(clinic *clinicschema.Clinic, weekday time.Weekday) clinicschema.DaySchedule {
	switch weekday {
	case time.Monday:
		return clinic.BookingSettings.WeeklySchedule.Monday
	case time.Tuesday:
		return clinic.BookingSettings.WeeklySchedule.Tuesday
	case time.Wednesday:
		return clinic.BookingSettings.WeeklySchedule.Wednesday
	case time.Thursday:
		return clinic.BookingSettings.WeeklySchedule.Thursday
	case time.Friday:
		return clinic.BookingSettings.WeeklySchedule.Friday
	case time.Saturday:
		return clinic.BookingSettings.WeeklySchedule.Saturday
	default:
		return clinic.BookingSettings.WeeklySchedule.Sunday
	}
}

func validateWithinSchedule(clinic *clinicschema.Clinic, startAt time.Time, endAt time.Time, location *time.Location) error {
	localStart := startAt.In(location)
	localEnd := endAt.In(location)

	if localStart.Format("2006-01-02") != localEnd.Format("2006-01-02") {
		return apperrors.BadRequest(
			"Appointment must fit within the clinic's opening hours.",
		)
	}

	schedule := getDaySchedule(clinic, localStart.Weekday())
	if !schedule.IsOpen {
		return apperrors.BadRequest("The clinic is closed on the selected day.")
	}

	openTime, err := time.ParseInLocation("15:04", schedule.OpenTime, location)
	if err != nil {
		return apperrors.BadRequest("The clinic has an invalid opening time configuration.")
	}

	closeTime, err := time.ParseInLocation("15:04", schedule.CloseTime, location)
	if err != nil {
		return apperrors.BadRequest("The clinic has an invalid closing time configuration.")
	}

	openAt := time.Date(
		localStart.Year(),
		localStart.Month(),
		localStart.Day(),
		openTime.Hour(),
		openTime.Minute(),
		0, 0, location,
	)

	closeAt := time.Date(
		localStart.Year(),
		localStart.Month(),
		localStart.Day(),
		closeTime.Hour(),
		closeTime.Minute(),
		0, 0, location,
	)

	if localStart.Before(openAt) || localEnd.After(closeAt) {
		return apperrors.BadRequest("Appointment time falls outside the clinic's opening hours.")
	}

	return nil
}

func mustLoadClinicTimezone(timezone string) *time.Location {
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return time.UTC
	}

	return location
}

func (service *AppointmentService) validateDoctor(
	ctx context.Context,
	clinicID bson.ObjectID,
	doctorUserID bson.ObjectID,
	requiredSpecializations []string,
) error {
	if len(requiredSpecializations) > 0 {
		return service.clinicMembershipService.ValidateActiveDoctorForSpecializations(
			ctx,
			clinicID,
			doctorUserID,
			requiredSpecializations,
		)
	}

	membership, err := service.clinicMembershipService.FindActiveByClinicAndUser(
		ctx,
		clinicID,
		doctorUserID,
	)
	if err != nil {
		return err
	}

	if membership.Role != membershipschema.DoctorRole {
		return apperrors.BadRequest(
			"The selected clinic member is not a doctor.",
		)
	}

	return nil
}

func (service *AppointmentService) validateAppointmentType(clinic *clinicschema.Clinic, appointmentType string) error {
	for _, supported := range clinic.SupportedAppointmentTypes {
		if string(supported) == appointmentType {
			return nil
		}
	}

	return apperrors.BadRequest(
		"This clinic does not support the selected appointment type.",
	)
}

func (service *AppointmentService) CheckAvailability(
	ctx context.Context,
	clinicID bson.ObjectID,
	input dto.CheckAvailabilityDto,
) (bool, error) {
	clinic, err := service.clinicsService.FindActiveByID(ctx, clinicID)
	if err != nil {
		return false, err
	}

	location, err := time.LoadLocation(clinic.Timezone)
	if err != nil {
		return false, apperrors.BadRequest(
			"The clinic has an invalid timezone configuration.",
		)
	}

	startAt := input.StartAt.UTC()

	if !startAt.After(time.Now().UTC()) {
		return false, apperrors.BadRequest(
			"Appointment time must be in the future.",
		)
	}

	// Generic appointments use a default 15-minute buffer.
	bufferMinutes := 15
	durationMinutes := input.DurationMinutes
	var requiredSpecializations []string

	if strings.TrimSpace(input.ClinicServiceID) != "" {
		// Validate and convert the service ID.
		serviceID, err := bson.ObjectIDFromHex(
			strings.TrimSpace(input.ClinicServiceID),
		)
		if err != nil {
			return false, apperrors.BadRequest(
				"Invalid clinic service ID.",
			)
		}

		clinicService, err := service.clinicServicesService.FindActiveClinicServiceByServiceID(
			ctx,
			clinicID,
			serviceID,
		)
		if err != nil {
			return false, err
		}

		// The clinic service is the source of truth.
		durationMinutes = clinicService.DurationMinutes
		bufferMinutes = clinicService.BufferMinutes
		requiredSpecializations = clinicService.RequiredSpecializations
		if len(requiredSpecializations) == 0 {
			return false, apperrors.BadRequest(
				"The selected service has no required doctor specializations configured.",
			)
		}
	} else {
		// Validate duration only for generic appointments.
		if durationMinutes < 15 || durationMinutes > 240 {
			return false, apperrors.BadRequest(
				"Appointment duration must be between 15 and 240 minutes.",
			)
		}
	}

	if durationMinutes < 15 || durationMinutes > 240 {
		return false, apperrors.BadRequest(
			"The clinic service has an invalid appointment duration.",
		)
	}

	if bufferMinutes < 0 || bufferMinutes > 120 {
		return false, apperrors.BadRequest(
			"The clinic service has an invalid buffer configuration.",
		)
	}

	endAt := startAt.Add(
		time.Duration(durationMinutes) * time.Minute,
	)

	reservedEndAt := endAt.Add(
		time.Duration(bufferMinutes) * time.Minute,
	)

	if err := validateWithinSchedule(
		clinic,
		startAt,
		reservedEndAt,
		location,
	); err != nil {
		return false, nil
	}

	var doctorUserID *bson.ObjectID

	if strings.TrimSpace(input.DoctorUserID) != "" {
		id, err := bson.ObjectIDFromHex(
			strings.TrimSpace(input.DoctorUserID),
		)
		if err != nil {
			return false, apperrors.BadRequest(
				"Invalid doctor user ID.",
			)
		}

		if err := service.validateDoctor(ctx, clinicID, id, requiredSpecializations); err != nil {
			return false, err
		}

		doctorUserID = &id
	}

	conflict, err := service.repository.HasConflict(
		ctx,
		clinicID,
		doctorUserID,
		startAt,
		reservedEndAt,
		nil,
	)
	if err != nil {
		return false, err
	}

	return !conflict, nil
}

func (service *AppointmentService) CreateAppointment(
	ctx context.Context,
	clinicID bson.ObjectID,
	createdBy *bson.ObjectID,
	input dto.CreateAppointmentDto,
) (*schema.Appointment, error) {
	// 1. Load active clinic.
	clinic, err := service.clinicsService.FindActiveByID(ctx, clinicID)
	if err != nil {
		return nil, err
	}

	location, err := time.LoadLocation(clinic.Timezone)
	if err != nil {
		return nil, apperrors.BadRequest(
			"The clinic has an invalid timezone configuration.",
		)
	}

	// 2. Validate appointment type against clinic settings.
	if err := service.validateAppointmentType(clinic, input.AppointmentType); err != nil {
		return nil, err
	}

	startAt := input.StartAt.In(location).UTC()

	if !startAt.After(time.Now().UTC()) {
		return nil, apperrors.BadRequest(
			"Appointment time must be in the future.",
		)
	}

	var (
		clinicServiceID         *bson.ObjectID
		serviceName             string
		serviceDuration         int
		consultationFee         float64
		currency                string
		doctorUserID            *bson.ObjectID
		bufferMinutes           = 15
		requiredSpecializations []string
	)

	serviceID := strings.TrimSpace(input.ClinicServiceID)

	// 3. SERVICE-AWARE BOOKING.
	if serviceID != "" {
		serviceObjectID, err := bson.ObjectIDFromHex(serviceID)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid clinic service ID.")
		}

		clinicService, err := service.clinicServicesService.FindClinicServiceByServiceID(
			ctx,
			clinicID,
			serviceObjectID,
		)
		if err != nil {
			return nil, err
		}

		if !clinicService.IsActive {
			return nil, apperrors.BadRequest(
				"The selected clinic service is not available.",
			)
		}

		// Validate appointment type against service settings.
		serviceSupportsAppointmentType := false

		for _, supportedType := range clinicService.SupportedAppointmentTypes {
			if supportedType == input.AppointmentType {
				serviceSupportsAppointmentType = true
				break
			}
		}

		if !serviceSupportsAppointmentType {
			return nil, apperrors.BadRequest(
				"The selected service does not support this appointment type.",
			)
		}

		// Validate service duration.
		if clinicService.DurationMinutes < 15 ||
			clinicService.DurationMinutes > 240 {
			return nil, apperrors.BadRequest(
				"The clinic service has an invalid appointment duration.",
			)
		}

		// Store service details.
		clinicServiceID = &serviceObjectID
		serviceName = clinicService.Name
		serviceDuration = clinicService.DurationMinutes
		consultationFee = clinicService.ConsultationFee
		currency = clinicService.Currency
		bufferMinutes = clinicService.BufferMinutes

		if bufferMinutes < 0 || bufferMinutes > 120 {
			return nil, apperrors.BadRequest(
				"The clinic service has an invalid appointment buffer.",
			)
		}

		// Service duration is the source of truth.
		input.DurationMinutes = clinicService.DurationMinutes

		requiredSpecializations = clinicService.RequiredSpecializations

		// 4. VALIDATE SELECTED DOCTOR OR AUTO-ASSIGN.
		if strings.TrimSpace(input.DoctorUserID) != "" {
			selectedDoctorID, err := bson.ObjectIDFromHex(
				strings.TrimSpace(input.DoctorUserID),
			)
			if err != nil {
				return nil, apperrors.BadRequest("Invalid doctor user ID.")
			}

			// If specializations are configured, the doctor must match.
			// Otherwise, any active clinic doctor is eligible.
			if err := service.validateDoctor(
				ctx,
				clinicID,
				selectedDoctorID,
				requiredSpecializations,
			); err != nil {
				return nil, err
			}

			doctorUserID = &selectedDoctorID

		} else {
			// Collect eligible doctors.
			var eligibleDoctorIDs []bson.ObjectID

			if len(requiredSpecializations) > 0 {
				eligibleDoctors, err := service.clinicMembershipService.FindActiveDoctorsBySpecializations(
					ctx,
					clinicID,
					requiredSpecializations,
					1,
					100,
				)
				if err != nil {
					return nil, err
				}

				for _, doctor := range eligibleDoctors.Doctors {
					eligibleDoctorIDs = append(
						eligibleDoctorIDs,
						doctor.User.ID,
					)
				}
			} else {
				// No specialization requirement:
				// any active clinic doctor can provide this service.
				eligibleDoctors, err := service.clinicMembershipService.FindActiveDoctorsForPublicBooking(
					ctx,
					clinicID,
					1,
					100,
					"",
				)
				if err != nil {
					return nil, err
				}

				for _, doctor := range eligibleDoctors.Doctors {
					eligibleDoctorIDs = append(
						eligibleDoctorIDs,
						doctor.User.ID,
					)
				}
			}

			if len(eligibleDoctorIDs) == 0 {
				return nil, apperrors.Conflict(
					"No qualified doctor is currently available for this clinic service.",
				)
			}

			// Automatically assign the first doctor without a conflict.
			endAt := startAt.Add(
				time.Duration(input.DurationMinutes) * time.Minute,
			)

			for _, candidateID := range eligibleDoctorIDs {
				candidateReservedEndAt := endAt.Add(
					time.Duration(bufferMinutes) * time.Minute,
				)

				conflict, err := service.repository.HasConflict(
					ctx,
					clinicID,
					&candidateID,
					startAt,
					candidateReservedEndAt,
					nil,
				)
				if err != nil {
					return nil, err
				}

				if !conflict {
					doctorUserID = &candidateID
					break
				}
			}

			if doctorUserID == nil {
				return nil, apperrors.Conflict(
					"No qualified doctor is available at the selected time.",
				)
			}
		}

	} else {
		// 5. GENERIC APPOINTMENT BOOKING.
		if input.DurationMinutes < 15 || input.DurationMinutes > 240 {
			return nil, apperrors.BadRequest(
				"Appointment duration must be between 15 and 240 minutes.",
			)
		}

		if strings.TrimSpace(input.DoctorUserID) != "" {
			id, err := bson.ObjectIDFromHex(input.DoctorUserID)
			if err != nil {
				return nil, apperrors.BadRequest("Invalid doctor user ID.")
			}

			if err := service.validateDoctor(ctx, clinicID, id, nil); err != nil {
				return nil, err
			}

			doctorUserID = &id
		}
	}

	// 6. VALIDATE FINAL APPOINTMENT DURATION.
	if input.DurationMinutes < 15 || input.DurationMinutes > 240 {
		return nil, apperrors.BadRequest(
			"Appointment duration must be between 15 and 240 minutes.",
		)
	}

	// 7. CALCULATE APPOINTMENT END TIME AND BUFFER.
	endAt := startAt.Add(
		time.Duration(input.DurationMinutes) * time.Minute,
	)

	reservedEndAt := endAt.Add(
		time.Duration(bufferMinutes) * time.Minute,
	)

	// 8. VALIDATE GUEST BOOKING SETTINGS.
	if strings.TrimSpace(input.ClinicPatientID) == "" &&
		!clinic.BookingSettings.AllowGuestBooking {
		return nil, apperrors.Forbidden(
			"This clinic does not allow guest appointment booking.",
		)
	}

	// 9. VALIDATE CLINIC OPERATING SCHEDULE.
	if err := validateWithinSchedule(
		clinic,
		startAt,
		reservedEndAt,
		location,
	); err != nil {
		return nil, err
	}

	// 10. FINAL APPOINTMENT CONFLICT CHECK.
	conflict, err := service.repository.HasConflict(
		ctx,
		clinicID,
		doctorUserID,
		startAt,
		reservedEndAt,
		nil,
	)
	if err != nil {
		return nil, err
	}

	if conflict {
		return nil, apperrors.Conflict(
			"The selected appointment time is unavailable.",
		)
	}

	// 11. FIND OR CREATE CLINIC PATIENT.
	var clinicPatientID bson.ObjectID

	if strings.TrimSpace(input.ClinicPatientID) != "" {
		patientID, err := bson.ObjectIDFromHex(input.ClinicPatientID)
		if err != nil {
			return nil, apperrors.BadRequest(
				"Invalid clinic patient ID.",
			)
		}

		patient, err := service.clinicPatientsService.FindByID(
			ctx,
			clinicID,
			patientID,
		)
		if err != nil {
			return nil, err
		}

		if patient.Status != clinicpatientschema.ClinicPatientActive {
			return nil, apperrors.BadRequest(
				"This patient is inactive in the clinic.",
			)
		}

		clinicPatientID = patient.ID

	} else {
		guestInput := patientdto.CreateGuestClinicPatientDto{
			FirstName: strings.TrimSpace(input.FirstName),
			LastName:  strings.TrimSpace(input.LastName),
			Phone:     strings.TrimSpace(input.Phone),
			Email:     strings.TrimSpace(input.Email),
		}

		patient, err := service.clinicPatientsService.CreateGuestPatient(
			ctx,
			clinicID,
			guestInput,
			clinicpatientschema.ClinicPatientSourceWebsiteBooking,
			createdBy,
		)
		if err != nil {
			return nil, err
		}

		clinicPatientID = patient.ID
	}

	// 12. PREPARE APPOINTMENT.
	now := time.Now().UTC()

	title := strings.TrimSpace(input.Title)

	if clinicServiceID != nil {
		title = serviceName
	}

	appointment := &schema.Appointment{
		ID:                     bson.NewObjectID(),
		ClinicID:               clinicID,
		ClinicPatientID:        clinicPatientID,
		DoctorUserID:           doctorUserID,
		ClinicServiceID:        clinicServiceID,
		ServiceName:            serviceName,
		ServiceDurationMinutes: serviceDuration,
		ConsultationFee:        consultationFee,
		Currency:               currency,
		AppointmentType:        input.AppointmentType,
		Status:                 schema.AppointmentPending,
		Title:                  title,
		Description:            strings.TrimSpace(input.Description),
		StartAt:                startAt,
		EndAt:                  endAt,
		BufferMinutes:          bufferMinutes,
		ReservedEndAt:          reservedEndAt,
		Timezone:               clinic.Timezone,
		CreatedBy:              createdBy,
		CreatedAt:              now,
		UpdatedAt:              now,
	}

	// 13. SAVE APPOINTMENT.
	return service.repository.Create(ctx, appointment)
}

func (service *AppointmentService) FindByID(ctx context.Context, clinicID bson.ObjectID, appointmentID bson.ObjectID) (*schema.Appointment, error) {
	appointment, err := service.repository.FindByID(
		ctx, clinicID, appointmentID,
	)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperrors.NotFound("Appointment not found.")
	}

	if err != nil {
		return nil, err
	}

	return appointment, nil
}

func (service *AppointmentService) FindByClinicID(ctx context.Context, clinicID bson.ObjectID, input dto.ListAppointmentsDto) ([]schema.Appointment, int64, error) {
	if _, err := service.clinicsService.FindActiveByID(ctx, clinicID); err != nil {
		return nil, 0, err
	}

	if input.Page < 1 {
		input.Page = 1
	}

	if input.Limit < 1 {
		input.Limit = 10
	}

	if input.Limit > 100 {
		input.Limit = 100
	}

	var status schema.AppointmentStatus

	if input.Status != "" {
		status = schema.AppointmentStatus(input.Status)

		switch status {
		case schema.AppointmentPending,
			schema.AppointmentConfirmed,
			schema.AppointmentCancelled,
			schema.AppointmentCompleted,
			schema.AppointmentNoShow:
		default:
			return nil, 0, apperrors.BadRequest(
				"Invalid appointment status.",
			)
		}
	}

	return service.repository.FindByClinicID(
		ctx, clinicID, input.Page, input.Limit, status,
	)
}

func (service *AppointmentService) Reschedule(ctx context.Context, clinicID bson.ObjectID, appointmentID bson.ObjectID, input dto.RescheduleAppointmentDto) (*schema.Appointment, error) {
	appointment, err := service.FindByID(ctx, clinicID, appointmentID)
	if err != nil {
		return nil, err
	}

	if appointment.Status == schema.AppointmentCancelled ||
		appointment.Status == schema.AppointmentCompleted ||
		appointment.Status == schema.AppointmentNoShow {
		return nil, apperrors.Conflict(
			"This appointment cannot be rescheduled.",
		)
	}

	if input.DurationMinutes < 15 || input.DurationMinutes > 240 {
		return nil, apperrors.BadRequest(
			"Appointment duration must be between 15 and 240 minutes.",
		)
	}

	location, err := time.LoadLocation(appointment.Timezone)
	if err != nil {
		return nil, apperrors.BadRequest(
			"Invalid clinic timezone.",
		)
	}

	startAt := input.StartAt.In(location).UTC()

	if !startAt.After(time.Now().UTC()) {
		return nil, apperrors.BadRequest(
			"Appointment time must be in the future.",
		)
	}

	endAt := startAt.Add(
		time.Duration(input.DurationMinutes) * time.Minute,
	)

	bufferMinutes := appointment.BufferMinutes

	reservedEndAt := endAt.Add(
		time.Duration(bufferMinutes) * time.Minute,
	)

	clinic, err := service.clinicsService.FindActiveByID(ctx, clinicID)
	if err != nil {
		return nil, err
	}

	if err := validateWithinSchedule(clinic, startAt, reservedEndAt, location); err != nil {
		return nil, err
	}

	conflict, err := service.repository.HasConflict(
		ctx, clinicID, appointment.DoctorUserID, startAt, reservedEndAt, &appointment.ID,
	)

	if err != nil {
		return nil, err
	}

	if conflict {
		return nil, apperrors.Conflict(
			"The selected appointment time is unavailable.",
		)
	}

	res := bson.M{
		"startAt":       startAt,
		"endAt":         endAt,
		"reservedEndAt": reservedEndAt,
		"bufferMinutes": bufferMinutes,
		"updatedAt":     time.Now().UTC(),
	}

	return service.repository.Update(
		ctx, clinicID, appointmentID, res,
	)
}

func (service *AppointmentService) AssignDoctor(
	ctx context.Context,
	clinicID bson.ObjectID,
	appointmentID bson.ObjectID,
	input dto.AssignDoctorDto,
) (*schema.Appointment, error) {
	appointment, err := service.FindByID(ctx, clinicID, appointmentID)
	if err != nil {
		return nil, err
	}

	if appointment.Status == schema.AppointmentCancelled ||
		appointment.Status == schema.AppointmentCompleted ||
		appointment.Status == schema.AppointmentNoShow {
		return nil, apperrors.Conflict(
			"Doctor cannot be assigned to this appointment.",
		)
	}

	doctorID, err := bson.ObjectIDFromHex(
		strings.TrimSpace(input.DoctorUserID),
	)
	if err != nil {
		return nil, apperrors.BadRequest(
			"Invalid doctor user ID.",
		)
	}

	// Retrieve service-specific specialization requirements.
	var requiredSpecializations []string

	if appointment.ClinicServiceID != nil {
		clinicService, err := service.clinicServicesService.FindClinicServiceByServiceID(
			ctx,
			clinicID,
			*appointment.ClinicServiceID,
		)
		if err != nil {
			return nil, err
		}

		requiredSpecializations = clinicService.RequiredSpecializations

		if len(requiredSpecializations) == 0 {
			return nil, apperrors.BadRequest(
				"The appointment service has no required doctor specializations configured.",
			)
		}
	}

	// Validate active clinic membership and specialization eligibility.
	if err := service.validateDoctor(
		ctx,
		clinicID,
		doctorID,
		requiredSpecializations,
	); err != nil {
		return nil, err
	}

	// Use the appointment's reserved period, including its buffer.
	reservedEndAt := appointment.ReservedEndAt

	// Fallback for older appointments.
	if reservedEndAt.IsZero() {
		bufferMinutes := appointment.BufferMinutes

		if bufferMinutes == 0 {
			bufferMinutes = 15
		}

		reservedEndAt = appointment.EndAt.Add(
			time.Duration(bufferMinutes) * time.Minute,
		)
	}

	conflict, err := service.repository.HasConflict(
		ctx,
		clinicID,
		&doctorID,
		appointment.StartAt,
		reservedEndAt,
		&appointment.ID,
	)
	if err != nil {
		return nil, err
	}

	if conflict {
		return nil, apperrors.Conflict(
			"The doctor is already booked during this period.",
		)
	}

	update := bson.M{
		"doctorUserId": doctorID,
		"updatedAt":    time.Now().UTC(),
	}

	return service.repository.Update(
		ctx,
		clinicID,
		appointmentID,
		update,
	)
}

// func (service *AppointmentService) AssignDoctor(ctx context.Context, clinicID bson.ObjectID, appointmentID bson.ObjectID, input dto.AssignDoctorDto) (*schema.Appointment, error) {
// 	appointment, err := service.FindByID(ctx, clinicID, appointmentID)
// 	if err != nil {
// 		return nil, err
// 	}

// 	if appointment.Status == schema.AppointmentCancelled ||
// 		appointment.Status == schema.AppointmentCompleted ||
// 		appointment.Status == schema.AppointmentNoShow {
// 		return nil, apperrors.Conflict(
// 			"Doctor cannot be assigned to this appointment.",
// 		)
// 	}

// 	doctorID, err := bson.ObjectIDFromHex(input.DoctorUserID)
// 	if err != nil {
// 		return nil, apperrors.BadRequest("Invalid doctor user ID.")
// 	}

// 	if err := service.validateDoctor(ctx, clinicID, doctorID); err != nil {
// 		return nil, err
// 	}

// 	reservedEndAt := appointment.ReservedEndAt

// // Fallback for older appointments that haven't populated ReservedEndAt.
// if reservedEndAt.IsZero() {
//     bufferMinutes := appointment.BufferMinutes

//     if bufferMinutes == 0 {
//         bufferMinutes = 15
//     }

//     reservedEndAt = appointment.EndAt.Add(
//         time.Duration(bufferMinutes) * time.Minute,
//     )
// }

// 	conflict, err := service.repository.HasConflict(
// 		ctx, clinicID, &doctorID, appointment.StartAt, reservedEndAt, &appointment.ID,
// 	)

// 	if err != nil {
// 		return nil, err
// 	}

// 	if conflict {
// 		return nil, apperrors.Conflict(
// 			"The doctor is already booked during this period.",
// 		)
// 	}

// 	update := bson.M{
// 		"doctorUserId": doctorID,
// 		"updatedAt":    time.Now().UTC(),
// 	}

// 	return service.repository.Update(
// 		ctx, clinicID, appointmentID, update,
// 	)
// }

func (service *AppointmentService) UpdateStatus(ctx context.Context, clinicID bson.ObjectID, appointmentID bson.ObjectID, status schema.AppointmentStatus, actorID *bson.ObjectID, reason string) (*schema.Appointment, error) {
	appointment, err := service.FindByID(ctx, clinicID, appointmentID)
	if err != nil {
		return nil, err
	}

	switch status {
	case schema.AppointmentConfirmed:
		if appointment.Status != schema.AppointmentPending {
			return nil, apperrors.Conflict("Only pending appointments can be confirmed.")
		}
	case schema.AppointmentCompleted, schema.AppointmentNoShow:
		if appointment.Status != schema.AppointmentConfirmed {
			return nil, apperrors.Conflict(
				"Only confirmed appointments can be completed or marked as no-show.",
			)
		}
	case schema.AppointmentCancelled:
		if appointment.Status != schema.AppointmentPending &&
			appointment.Status != schema.AppointmentConfirmed {
			return nil, apperrors.Conflict(
				"Only pending or confirmed appointments can be cancelled.",
			)
		}

	default:
		return nil, apperrors.BadRequest(
			"Invalid appointment status transition.",
		)
	}

	update := bson.M{
		"status":    status,
		"updatedAt": time.Now().UTC(),
	}

	if status == schema.AppointmentCancelled {
		now := time.Now().UTC()
		update["cancelledAt"] = now
		update["cancelledBy"] = actorID
		update["cancellationReason"] = strings.TrimSpace(reason)
	}

	return service.repository.Update(
		ctx, clinicID, appointmentID, update,
	)
}

func (service *AppointmentService) ListAvailableSlots(
	ctx context.Context,
	clinicID bson.ObjectID,
	input dto.ListAvailableSlotsDto,
) (*dto.AvailableSlotsResponseDto, error) {
	clinic, err := service.clinicsService.FindActiveByID(ctx, clinicID)
	if err != nil {
		return nil, err
	}

	location, err := time.LoadLocation(clinic.Timezone)
	if err != nil {
		return nil, apperrors.BadRequest(
			"The clinic has an invalid timezone configuration.",
		)
	}

	date, err := time.ParseInLocation(
		"2006-01-02",
		strings.TrimSpace(input.Date),
		location,
	)
	if err != nil {
		return nil, apperrors.BadRequest(
			"Invalid date. Use YYYY-MM-DD",
		)
	}

	today := time.Now().In(location)

	if date.Format("2006-01-02") < today.Format("2006-01-02") {
		return nil, apperrors.BadRequest(
			"Cannot retrieve appointment slots for a past date.",
		)
	}

	durationMinutes := input.DurationMinutes

	if durationMinutes == 0 {
		durationMinutes = clinic.BookingSettings.AppointmentDurationMinutes
	}

	if durationMinutes == 0 {
		durationMinutes = 30
	}

	if durationMinutes < 15 || durationMinutes > 240 {
		return nil, apperrors.BadRequest(
			"Appointment duration must be between 15 and 240 minutes.",
		)
	}

	bufferMinutes := 15

	if input.BufferMinutes != nil {
		bufferMinutes = *input.BufferMinutes
	}

	if bufferMinutes < 0 || bufferMinutes > 120 {
		return nil, apperrors.BadRequest(
			"Appointment buffer must be between 0 and 120 minutes.",
		)
	}

	var doctorUserID *bson.ObjectID

	if strings.TrimSpace(input.DoctorUserID) != "" {
		id, err := bson.ObjectIDFromHex(
			strings.TrimSpace(input.DoctorUserID),
		)
		if err != nil {
			return nil, apperrors.BadRequest(
				"Invalid doctor user ID.",
			)
		}

		// Generic availability: validate active doctor membership.
		// Service-specific eligibility is checked by the public
		// service-booking flow before this method is called.
		if err := service.validateDoctor(
			ctx,
			clinic.ID,
			id,
			nil,
		); err != nil {
			return nil, err
		}

		doctorUserID = &id
	}

	schedule := getDaySchedule(clinic, date.Weekday())

	result := &dto.AvailableSlotsResponseDto{
		Date:            date.Format("2006-01-02"),
		Timezone:        clinic.Timezone,
		DurationMinutes: durationMinutes,
		Slots:           make([]dto.AvailableSlotDto, 0),
	}

	if !schedule.IsOpen {
		return result, nil
	}

	openTime, err := time.ParseInLocation(
		"15:04",
		schedule.OpenTime,
		location,
	)
	if err != nil {
		return nil, apperrors.BadRequest(
			"The clinic has an invalid opening time configuration.",
		)
	}

	closeTime, err := time.ParseInLocation(
		"15:04",
		schedule.CloseTime,
		location,
	)
	if err != nil {
		return nil, apperrors.BadRequest(
			"The clinic has an invalid closing time configuration.",
		)
	}

	openAt := time.Date(
		date.Year(),
		date.Month(),
		date.Day(),
		openTime.Hour(),
		openTime.Minute(),
		0,
		0,
		location,
	)

	closeAt := time.Date(
		date.Year(),
		date.Month(),
		date.Day(),
		closeTime.Hour(),
		closeTime.Minute(),
		0,
		0,
		location,
	)

	duration := time.Duration(durationMinutes) * time.Minute
	buffer := time.Duration(bufferMinutes) * time.Minute

	slotInterval := duration + buffer

	now := time.Now().In(location)

	for slotStart := openAt; !slotStart.Add(slotInterval).After(closeAt); slotStart = slotStart.Add(slotInterval) {

		slotEnd := slotStart.Add(duration)
		reservedEndAt := slotEnd.Add(buffer)

		if !slotStart.After(now) {
			continue
		}

		startUTC := slotStart.UTC()
		endUTC := slotEnd.UTC()
		reservedEndUTC := reservedEndAt.UTC()

		conflict, err := service.repository.HasConflict(
			ctx,
			clinicID,
			doctorUserID,
			startUTC,
			reservedEndUTC,
			nil,
		)
		if err != nil {
			return nil, err
		}

		if conflict {
			continue
		}

		result.Slots = append(
			result.Slots,
			dto.AvailableSlotDto{
				StartAt: startUTC.Format(time.RFC3339),
				EndAt:   endUTC.Format(time.RFC3339),
				Label: slotStart.Format("3:04 PM") +
					"-" +
					slotEnd.Format("3:04 PM"),
			},
		)
	}

	return result, nil
}

// func (service *AppointmentService) ListAvailableSlots(
//     ctx context.Context,
//     clinicID bson.ObjectID,
//     input dto.ListAvailableSlotsDto,
// ) (*dto.AvailableSlotsResponseDto, error) {
//     clinic, err := service.clinicsService.FindActiveByID(ctx, clinicID)
//     if err != nil {
//         return nil, err
//     }

//     location, err := time.LoadLocation(clinic.Timezone)
//     if err != nil {
//         return nil, apperrors.BadRequest(
//             "The clinic has an invalid timezone configuration.",
//         )
//     }

//     date, err := time.ParseInLocation(
//         "2006-01-02",
//         strings.TrimSpace(input.Date),
//         location,
//     )
//     if err != nil {
//         return nil, apperrors.BadRequest(
//             "Invalid date. Use YYYY-MM-DD",
//         )
//     }

//     today := time.Now().In(location)
//     if date.Format("2006-01-02") < today.Format("2006-01-02") {
//         return nil, apperrors.BadRequest(
//             "Cannot retrieve appointment slots for a past date.",
//         )
//     }

//     durationMinutes := input.DurationMinutes

//     if durationMinutes == 0 {
//         durationMinutes = clinic.BookingSettings.AppointmentDurationMinutes
//     }

//     if durationMinutes == 0 {
//         durationMinutes = 30
//     }

//     if durationMinutes < 15 || durationMinutes > 240 {
//         return nil, apperrors.BadRequest(
//             "Appointment duration must be between 15 and 240 minutes.",
//         )
//     }

//     bufferMinutes := 15

//     if input.BufferMinutes != nil {
//         bufferMinutes = *input.BufferMinutes
//     }

//     if bufferMinutes < 0 || bufferMinutes > 120 {
//         return nil, apperrors.BadRequest(
//             "Appointment buffer must be between 0 and 120 minutes.",
//         )
//     }

//     var doctorUserID *bson.ObjectID

//     if strings.TrimSpace(input.DoctorUserID) != "" {
//         id, err := bson.ObjectIDFromHex(input.DoctorUserID)
//         if err != nil {
//             return nil, apperrors.BadRequest(
//                 "Invalid doctor user ID.",
//             )
//         }

//         if err := service.validateDoctor(ctx, clinic.ID, id); err != nil {
//             return nil, err
//         }

//         doctorUserID = &id
//     }

//     schedule := getDaySchedule(clinic, date.Weekday())

//     result := &dto.AvailableSlotsResponseDto{
//         Date:            date.Format("2006-01-02"),
//         Timezone:        clinic.Timezone,
//         DurationMinutes: durationMinutes,
//         Slots:           make([]dto.AvailableSlotDto, 0),
//     }

//     if !schedule.IsOpen {
//         return result, nil
//     }

//     openTime, err := time.ParseInLocation(
//         "15:04",
//         schedule.OpenTime,
//         location,
//     )
//     if err != nil {
//         return nil, apperrors.BadRequest(
//             "The clinic has an invalid opening time configuration.",
//         )
//     }

//     closeTime, err := time.ParseInLocation(
//         "15:04",
//         schedule.CloseTime,
//         location,
//     )
//     if err != nil {
//         return nil, apperrors.BadRequest(
//             "The clinic has an invalid closing time configuration.",
//         )
//     }

//     openAt := time.Date(
//         date.Year(),
//         date.Month(),
//         date.Day(),
//         openTime.Hour(),
//         openTime.Minute(),
//         0,
//         0,
//         location,
//     )

//     closeAt := time.Date(
//         date.Year(),
//         date.Month(),
//         date.Day(),
//         closeTime.Hour(),
//         closeTime.Minute(),
//         0,
//         0,
//         location,
//     )

//     duration := time.Duration(durationMinutes) * time.Minute
//     buffer := time.Duration(bufferMinutes) * time.Minute

//     slotInterval := duration + buffer

//     now := time.Now()

//     for slotStart := openAt;
//         !slotStart.Add(slotInterval).After(closeAt);
//         slotStart = slotStart.Add(slotInterval) {

//         slotEnd := slotStart.Add(duration)

//         reservedEndAt := slotEnd.Add(buffer)

//         if !slotStart.After(now) {
//             continue
//         }

//         startUTC := slotStart.UTC()
//         endUTC := slotEnd.UTC()
//         reservedEndUTC := reservedEndAt.UTC()

//         conflict, err := service.repository.HasConflict(
//             ctx,
//             clinicID,
//             doctorUserID,
//             startUTC,
//             reservedEndUTC,
//             nil,
//         )
//         if err != nil {
//             return nil, err
//         }

//         if conflict {
//             continue
//         }

//         result.Slots = append(
//             result.Slots,
//             dto.AvailableSlotDto{
//                 StartAt: startUTC.Format(time.RFC3339),
//                 EndAt:   endUTC.Format(time.RFC3339),
//                 Label: slotStart.Format("3:04 PM") +
//                     "-" +
//                     slotEnd.Format("3:04 PM"),
//             },
//         )
//     }

//     return result, nil
// }
