package clinicwidgets

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/appointments"
	appointmentsdto "github.com/Adeyod/medicare-backend/internal/modules/appointments/dto"
	appointmentschema "github.com/Adeyod/medicare-backend/internal/modules/appointments/schema"
	clinicagents "github.com/Adeyod/medicare-backend/internal/modules/clinic-agents"
	clinicagentschema "github.com/Adeyod/medicare-backend/internal/modules/clinic-agents/schema"
	clinicmemberships "github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships"
	clinicmembershipdto "github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships/dto"
	clinicservices "github.com/Adeyod/medicare-backend/internal/modules/clinic-services"
	clinicservicesschema "github.com/Adeyod/medicare-backend/internal/modules/clinic-services/schema"
	dto "github.com/Adeyod/medicare-backend/internal/modules/clinic-widgets/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-widgets/repository"
	schema "github.com/Adeyod/medicare-backend/internal/modules/clinic-widgets/schema"
	clinics "github.com/Adeyod/medicare-backend/internal/modules/clinics"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClinicWidgetsService struct {
	repository     *repository.ClinicWidgetRepository
	clinics        *clinics.ClinicsService
	agents         *clinicagents.ClinicAgentsService
	memberships    *clinicmemberships.ClinicMembershipService
	appointments   *appointments.AppointmentService
	clinicServices *clinicservices.ClinicServicesService
}

func NewClinicWidgetsService(
	repository *repository.ClinicWidgetRepository,
	clinics *clinics.ClinicsService,
	agents *clinicagents.ClinicAgentsService,
	memberships *clinicmemberships.ClinicMembershipService,
	appointments *appointments.AppointmentService,
	clinicServices *clinicservices.ClinicServicesService,
) *ClinicWidgetsService {
	return &ClinicWidgetsService{
		repository:     repository,
		clinics:        clinics,
		agents:         agents,
		memberships:    memberships,
		appointments:   appointments,
		clinicServices: clinicServices,
	}
}

func generatePublicID() (string, error) {
	bytes := make([]byte, 24)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}

func normalizeDomains(domains []string) ([]string, error) {
	normalized := make([]string, 0, len(domains))
	seen := make(map[string]bool)

	for _, domain := range domains {
		domain = strings.TrimSpace(strings.ToLower(domain))

		if domain == "" {
			continue
		}

		if strings.Contains(domain, "://") {
			parsed, err := url.Parse(domain)
			if err != nil || parsed.Hostname() == "" {
				return nil, apperrors.BadRequest(
					"One or more allowed domains are invalid.",
				)
			}
			domain = parsed.Hostname()
		} else {
			parsed, err := url.Parse("//" + domain)
			if err != nil || parsed.Hostname() == "" {
				return nil, apperrors.BadRequest(
					"One or more allowed domains are invalid.",
				)
			}
			domain = parsed.Hostname()
		}

		if net.ParseIP(domain) == nil {
			if strings.Contains(domain, " ") || strings.Contains(domain, "/") {
				return nil, apperrors.BadRequest(
					"One or more allowed domains are invalid.",
				)
			}
		}

		if !seen[domain] {
			normalized = append(normalized, domain)
			seen[domain] = true
		}
	}

	return normalized, nil
}

func (service *ClinicWidgetsService) validateClinic(
	ctx context.Context,
	clinicID bson.ObjectID,
) error {
	_, err := service.clinics.FindActiveByID(ctx, clinicID)
	return err
}

func (service *ClinicWidgetsService) validateAgent(
	ctx context.Context,
	clinicID bson.ObjectID,
	agentID bson.ObjectID,
) error {
	agent, err := service.agents.FindByID(ctx, clinicID, agentID)
	if err != nil {
		return err
	}

	if agent.Status != "ACTIVE" {
		return apperrors.BadRequest(
			"Only active AI agents can be assigned to a clinic widget.",
		)
	}

	return nil
}

func (service *ClinicWidgetsService) Create(
	ctx context.Context,
	clinicID bson.ObjectID,
	createdBy bson.ObjectID,
	input dto.CreateClinicWidgetDto,
) (*schema.ClinicWidget, error) {
	if err := service.validateClinic(ctx, clinicID); err != nil {
		return nil, err
	}

	agentID, err := bson.ObjectIDFromHex(input.AgentID)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid AI agent ID")
	}

	if err := service.validateAgent(ctx, clinicID, agentID); err != nil {
		return nil, err
	}

	domains, err := normalizeDomains(input.AllowedDomains)
	if err != nil {
		return nil, err
	}

	publicID, err := generatePublicID()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	widget := &schema.ClinicWidget{
		ClinicID:       clinicID,
		AgentID:        agentID,
		Name:           strings.TrimSpace(input.Name),
		PublicID:       publicID,
		AllowedDomains: domains,
		IsActive:       true,
		CreatedBy:      createdBy,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	return service.repository.Create(ctx, widget)
}

func (service *ClinicWidgetsService) FindByID(
	ctx context.Context,
	clinicID bson.ObjectID,
	widgetID bson.ObjectID,
) (*schema.ClinicWidget, error) {
	if err := service.validateClinic(ctx, clinicID); err != nil {
		return nil, err
	}

	widget, err := service.repository.FindByID(ctx, clinicID, widgetID)
	if err == mongo.ErrNoDocuments {
		return nil, apperrors.NotFound("Clinic widget not found")
	}

	if err != nil {
		return nil, err
	}

	return widget, nil
}

func (service *ClinicWidgetsService) FindByClinicID(
	ctx context.Context,
	clinicID bson.ObjectID,
	page int,
	limit int,
) ([]schema.ClinicWidget, int64, error) {
	if err := service.validateClinic(ctx, clinicID); err != nil {
		return nil, 0, err
	}

	return service.repository.FindByClinicID(ctx, clinicID, page, limit)

}

func (service *ClinicWidgetsService) Update(
	ctx context.Context,
	clinicID bson.ObjectID,
	widgetID bson.ObjectID,
	input dto.UpdateClinicWidgetDto,
) (*schema.ClinicWidget, error) {
	if _, err := service.FindByID(ctx, clinicID, widgetID); err != nil {
		return nil, err
	}

	updateFields := bson.M{}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, apperrors.BadRequest("Widget name cannot be empty.")
		}
		updateFields["name"] = name
	}

	if input.AgentID != nil {
		agentID, err := bson.ObjectIDFromHex(*input.AgentID)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid AI agent ID")
		}

		if err := service.validateAgent(ctx, clinicID, agentID); err != nil {
			return nil, err
		}

		updateFields["agentId"] = agentID
	}

	if input.AllowedDomains != nil {
		domains, err := normalizeDomains(*input.AllowedDomains)
		if err != nil {
			return nil, err
		}

		updateFields["allowedDomains"] = domains
	}

	if len(updateFields) == 0 {
		return nil, apperrors.BadRequest(
			"No valid fields provided for update",
		)
	}

	widget, err := service.repository.Update(
		ctx,
		clinicID,
		widgetID,
		updateFields,
	)

	if err != nil {
		return nil, err
	}

	return widget, nil
}

func (service *ClinicWidgetsService) UpdateStatus(
	ctx context.Context,
	clinicID bson.ObjectID,
	widgetID bson.ObjectID,
	status dto.UpdateClinicWidgetStatusDto,
) (*schema.ClinicWidget, error) {
	if _, err := service.FindByID(ctx, clinicID, widgetID); err != nil {
		return nil, err
	}

	if status.IsActive == nil {
		return nil, apperrors.BadRequest("Widget status is required.")
	}

	widget, err := service.repository.Update(
		ctx, clinicID, widgetID,
		bson.M{
			"isActive": *status.IsActive,
		},
	)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperrors.NotFound("Clinic widget not found.")
	}

	if err != nil {
		return nil, err
	}

	return widget, nil
}

func (service *ClinicWidgetsService) Delete(
	ctx context.Context,
	clinicID bson.ObjectID,
	widgetID bson.ObjectID,
) error {
	if _, err := service.FindByID(ctx, clinicID, widgetID); err != nil {
		return err
	}

	err := service.repository.Delete(ctx, clinicID, widgetID)
	if err == mongo.ErrNoDocuments {
		return apperrors.NotFound("Clinic widget not found.")
	}

	return err
}

// This method is intended for the future public chatbot/widget bootstrap flow.
// It resolves only active widgets and does not expose inactive or deleted widgets.
func (service *ClinicWidgetsService) FindActiveByPublicID(
	ctx context.Context,
	publicID string,
) (*schema.ClinicWidget, error) {
	widget, err := service.repository.FindByPublicID(ctx, publicID)
	if err == mongo.ErrNoDocuments {
		return nil, apperrors.NotFound("Clinic widget not found or inactive.")
	}

	if err != nil {
		return nil, err
	}
	return widget, nil
}

func (service *ClinicWidgetsService) FindPublicConfigByPublicID(
	ctx context.Context,
	publicID string,
) (*dto.PublicClinicWidgetResponse, error) {

	widget, err := service.FindActiveByPublicID(ctx, publicID)
	if err != nil {
		return nil, err
	}

	// Ensure the clinic is still active.
	clinic, err := service.clinics.FindActiveByID(ctx, widget.ClinicID)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperrors.NotFound(
			"Clinic widget not found or unavailable.",
		)
	}

	if err != nil {
		return nil, err
	}

	if clinic.Status != "ACTIVE" || clinic.DeletedAt != nil {
		return nil, apperrors.NotFound("Clinic widget not found or unavailable.")
	}

	// Resolve the widget's assigned agent.
	agent, err := service.agents.FindByID(
		ctx,
		widget.ClinicID,
		widget.AgentID,
	)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperrors.NotFound(
			"Clinic widget not found or unavailable.",
		)
	}

	if err != nil {
		return nil, err
	}

	// Do not initialize a widget whose assigned agent is inactive.
	if agent.Status != "ACTIVE" {
		return nil, apperrors.NotFound(
			"Clinic widget not found or unavailable.",
		)
	}

	appointmentTypes := make([]string, 0, len(clinic.SupportedAppointmentTypes))

	for _, appointmentType := range clinic.SupportedAppointmentTypes {
		appointmentTypes = append(appointmentTypes, string(appointmentType))
	}

	return &dto.PublicClinicWidgetResponse{
		PublicID:         widget.PublicID,
		Name:             widget.Name,
		WelcomeMessage:   agent.WelcomeMessage,
		FallbackMessage:  agent.FallbackMessage,
		AppointmentTypes: appointmentTypes,
	}, nil
}

func (service *ClinicWidgetsService) ResolvePublicChat(
	ctx context.Context,
	publicID string,
	origin string,
) (*schema.ClinicWidget, *clinicagentschema.ClinicAgent, error) {
	widget, err := service.ResolvePublicWidget(
		ctx,
		publicID,
		origin,
	)
	if err != nil {
		return nil, nil, err
	}

	agent, err := service.agents.FindByID(
		ctx,
		widget.ClinicID,
		widget.AgentID,
	)
	if err != nil {
		return nil, nil, apperrors.NotFound(
			"Clinic widget not found or unavailable.",
		)
	}

	if agent.Status != clinicagentschema.AgentActive {
		return nil, nil, apperrors.NotFound(
			"Clinic widget not found or unavailable.",
		)
	}

	return widget, agent, nil
}

func (service *ClinicWidgetsService) FindPublicDoctors(
	ctx context.Context,
	publicID string,
	origin string,
	page int,
	limit int,
	searchParams string,
) (*dto.PublicClinicDoctorListResponse, error) {
	widget, err := service.ResolvePublicWidget(ctx, publicID, origin)
	if err != nil {
		return nil, err
	}

	result, err := service.memberships.FindActiveDoctorsForPublicBooking(
		ctx, widget.ClinicID, page, limit, searchParams,
	)
	if err != nil {
		return nil, err
	}

	publicDoctors := make([]dto.PublicClinicDoctor, 0, len(result.Doctors))

	for _, doctor := range result.Doctors {
		if doctor.Profile == nil {
			continue
		}

		publicDoctors = append(publicDoctors, dto.PublicClinicDoctor{
			UserID:                doctor.Profile.UserID,
			ProfessionalTitle:     doctor.Profile.ProfessionalTitle,
			Specializations:       doctor.Profile.Specializations,
			PrimarySpecialization: doctor.Profile.PrimarySpecialization,
			Bio:                   doctor.Profile.Bio,
		})
	}

	return &dto.PublicClinicDoctorListResponse{
		Doctors:     publicDoctors,
		TotalCounts: result.TotalCounts,
		TotalPages:  result.TotalPages,
		Page:        page,
		Limit:       limit,
	}, nil
}

func (service *ClinicWidgetsService) ResolvePublicWidget(
	ctx context.Context,
	publicID string,
	origin string,
) (*schema.ClinicWidget, error) {
	widget, err := service.FindActiveByPublicID(ctx, publicID)
	if err != nil {
		return nil, err
	}

	if err := service.validateClinic(ctx, widget.ClinicID); err != nil {
		return nil, apperrors.NotFound(
			"Clinic widget not found or unavailable.",
		)
	}

	// Empty Origin is permitted for Postman and non-browser clients.
	if strings.TrimSpace(origin) != "" {
		parsed, parseErr := url.Parse(origin)
		if parseErr != nil || parsed.Hostname() == "" {
			return nil, apperrors.BadRequest(
				"Invalid request origin.",
			)
		}

		requestHost := strings.ToLower(parsed.Hostname())
		allowed := false

		for _, domain := range widget.AllowedDomains {
			if requestHost == strings.ToLower(strings.TrimSpace(domain)) {
				allowed = true
				break
			}
		}

		if !allowed {
			return nil, apperrors.BadRequest(
				"This website is not allowed to use this clinic widget.",
			)
		}
	}

	return widget, nil
}

func (service *ClinicWidgetsService) ListPublicAvailableSlots(
	ctx context.Context, clinicID bson.ObjectID, input appointmentsdto.ListAvailableSlotsDto,
) (*appointmentsdto.AvailableSlotsResponseDto, error) {
	slots, err := service.appointments.ListAvailableSlots(ctx, clinicID, input)
	if err != nil {
		return nil, err
	}

	return slots, nil
}

func (service *ClinicWidgetsService) CheckPublicAppointmentAvailability(
	ctx context.Context, clinicID bson.ObjectID, input appointmentsdto.CheckAvailabilityDto,
) (bool, error) {
	available, err := service.appointments.CheckAvailability(ctx, clinicID, input)
	if err != nil {
		return false, err
	}

	return available, nil
}

func (service *ClinicWidgetsService) CreatePublicAppointment(
	ctx context.Context,
	clinicID bson.ObjectID,
	createdBy *bson.ObjectID,
	input appointmentsdto.CreateAppointmentDto,
) (*appointmentschema.Appointment, error) {
	if strings.TrimSpace(input.ClinicServiceID) == "" {
		return nil, apperrors.BadRequest("Please select a clinic service before booking an appointment")
	}

	appointment, err := service.appointments.CreateAppointment(
		ctx, clinicID, createdBy, input,
	)
	if err != nil {
		return nil, err
	}

	return appointment, nil
}

func (service *ClinicWidgetsService) FindPublicServices(
	ctx context.Context, publicID string, origin string, page int, limit int,
) ([]clinicservicesschema.ClinicService, error) {
	widget, err := service.ResolvePublicWidget(ctx, publicID, origin)
	if err != nil {
		return nil, err
	}

	return service.clinicServices.FindActiveClinicServiceByClinicID(
		ctx, widget.ClinicID, page, limit,
	)
}

func (service *ClinicWidgetsService) FindPublicDoctorsByService(ctx context.Context, publicID string, origin string, serviceID bson.ObjectID, page int, limit int) (*dto.PublicClinicDoctorListResponse, error) {
	widget, err := service.ResolvePublicWidget(ctx, publicID, origin)
	if err != nil {
		return nil, err
	}

	if serviceID.IsZero() {
		return nil, apperrors.BadRequest("Invalid clinic service ID")
	}

	clinicService, err := service.clinicServices.FindClinicServiceByServiceID(
		ctx, widget.ClinicID, serviceID,
	)
	if err != nil {
		return nil, err
	}

	if !clinicService.IsActive {
		return nil, apperrors.NotFound("Clinic service not found or inactive.")
	}

	result, err := service.memberships.FindActiveDoctorsBySpecializations(
		ctx,
		widget.ClinicID, clinicService.RequiredSpecializations,
		page,
		limit,
	)
	if err != nil {
		return nil, err
	}

	publicDoctors := make([]dto.PublicClinicDoctor, 0, len(result.Doctors))

	for _, doctor := range result.Doctors {
		if doctor.Profile == nil {
			continue
		}

		publicDoctors = append(publicDoctors, dto.PublicClinicDoctor{
			UserID:                doctor.Profile.UserID,
			ProfessionalTitle:     doctor.Profile.ProfessionalTitle,
			Specializations:       doctor.Profile.Specializations,
			PrimarySpecialization: doctor.Profile.PrimarySpecialization,
			Bio:                   doctor.Profile.Bio,
		})
	}

	return &dto.PublicClinicDoctorListResponse{
		Doctors:     publicDoctors,
		TotalCounts: result.TotalCounts,
		TotalPages:  result.TotalPages,
		Page:        page,
		Limit:       limit,
	}, nil
}

func (service *ClinicWidgetsService) ListPublicServiceAvailableSlots(
	ctx context.Context,
	publicID string,
	serviceID bson.ObjectID,
	origin string,
	input appointmentsdto.ListAvailableSlotsDto,
) (*dto.PublicServiceAvailableSlotsResponse, error) {
	// 1. Resolve public widget and clinic.
	widget, err := service.ResolvePublicWidget(ctx, publicID, origin)
	if err != nil {
		return nil, err
	}

	// 2. Find clinic service.
	clinicService, err := service.clinicServices.FindClinicServiceByServiceID(
		ctx,
		widget.ClinicID,
		serviceID,
	)
	if err != nil {
		return nil, err
	}

	if !clinicService.IsActive {
		return nil, apperrors.BadRequest(
			"This clinic service is not currently available.",
		)
	}

	// 3. Validate service duration.
	if clinicService.DurationMinutes < 15 ||
		clinicService.DurationMinutes > 240 {
		return nil, apperrors.BadRequest(
			"Clinic service duration must be between 15 and 240 minutes.",
		)
	}

	// Always use the clinic service's configured duration.
	input.DurationMinutes = clinicService.DurationMinutes

	// 4. Validate and apply service buffer.
	bufferMinutes := clinicService.BufferMinutes

	if bufferMinutes < 0 || bufferMinutes > 120 {
		return nil, apperrors.BadRequest(
			"This clinic service has an invalid appointment buffer.",
		)
	}

	// Always use the service's configured buffer.
	input.BufferMinutes = &bufferMinutes

	// 5. Find eligible active clinic doctors.
	var eligibleDoctors *clinicmembershipdto.ClinicDoctorListResponse

	if len(clinicService.RequiredSpecializations) > 0 {
		eligibleDoctors, err = service.memberships.FindActiveDoctorsBySpecializations(
			ctx,
			widget.ClinicID,
			clinicService.RequiredSpecializations,
			1,
			100,
		)
	} else {
		eligibleDoctors, err = service.memberships.FindActiveDoctorsForPublicBooking(
			ctx,
			widget.ClinicID,
			1,
			100,
			"",
		)
	}

	if err != nil {
		return nil, err
	}

	// 6. If the visitor selected a doctor, validate eligibility
	// and restrict availability checking to that doctor.
	if input.DoctorUserID != "" {
		selectedDoctorID, parseErr := bson.ObjectIDFromHex(input.DoctorUserID)
		if parseErr != nil {
			return nil, apperrors.BadRequest("Invalid doctor ID.")
		}

		var selectedDoctor *clinicmembershipdto.ClinicDoctor

		fmt.Printf("This is the selected doctor ID: %s", input.DoctorUserID)
		fmt.Printf("This is the selected doctor ID: %s", selectedDoctorID)

		for i := range eligibleDoctors.Doctors {
			if eligibleDoctors.Doctors[i].User.ID == selectedDoctorID {
				selectedDoctor = &eligibleDoctors.Doctors[i]
				break
			}
		}

		if selectedDoctor == nil {
			return nil, apperrors.BadRequest(
				"The selected doctor is not eligible to provide this clinic service.",
			)
		}

		eligibleDoctors.Doctors = []clinicmembershipdto.ClinicDoctor{
			*selectedDoctor,
		}
	}

	// 7. Prepare response.
	result := &dto.PublicServiceAvailableSlotsResponse{
		ServiceID:       clinicService.ID.Hex(),
		ServiceName:     clinicService.Name,
		Date:            input.Date,
		DurationMinutes: clinicService.DurationMinutes,
		Slots:           make([]dto.PublicServiceAvailableSlot, 0),
	}

	// 8. If there are no eligible doctors, validate the requested
	// date and return an empty availability list.
	if len(eligibleDoctors.Doctors) == 0 {
		metadata, err := service.appointments.ListAvailableSlots(
			ctx,
			widget.ClinicID,
			input,
		)
		if err != nil {
			return nil, err
		}

		result.Timezone = metadata.Timezone

		return result, nil
	}

	// 9. Collect available slots across eligible doctors.
	slotMap := make(map[string]*dto.PublicServiceAvailableSlot)

	for _, doctor := range eligibleDoctors.Doctors {
		doctorInput := input
		doctorInput.DoctorUserID = doctor.User.ID.Hex()

		availability, err := service.appointments.ListAvailableSlots(
			ctx,
			widget.ClinicID,
			doctorInput,
		)
		if err != nil {
			return nil, err
		}

		if result.Timezone == "" {
			result.Timezone = availability.Timezone
		}

		// Merge slots with identical start and end times.
		for _, slot := range availability.Slots {
			key := slot.StartAt + "|" + slot.EndAt

			existing, exists := slotMap[key]

			if !exists {
				slotMap[key] = &dto.PublicServiceAvailableSlot{
					StartAt:          slot.StartAt,
					EndAt:            slot.EndAt,
					Label:            slot.Label,
					AvailableDoctors: []string{doctor.User.ID.Hex()},
				}
				continue
			}

			existing.AvailableDoctors = append(
				existing.AvailableDoctors,
				doctor.User.ID.Hex(),
			)
		}
	}

	// 10. Convert map to response slice.
	for _, slot := range slotMap {
		result.Slots = append(result.Slots, *slot)
	}

	// 11. Sort slots chronologically.
	sort.Slice(result.Slots, func(i, j int) bool {
		return result.Slots[i].StartAt < result.Slots[j].StartAt
	})

	return result, nil
}
