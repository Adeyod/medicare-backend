package clinicwidgets

import (
	"github.com/Adeyod/medicare-backend/internal/modules/appointments"
	clinicagents "github.com/Adeyod/medicare-backend/internal/modules/clinic-agents"
	clinicmemberships "github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships"
	clinicservices "github.com/Adeyod/medicare-backend/internal/modules/clinic-services"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-widgets/repository"
	clinics "github.com/Adeyod/medicare-backend/internal/modules/clinics"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClinicWidgetsModule struct {
	Repository *repository.ClinicWidgetRepository
	Service    *ClinicWidgetsService
	Controller *ClinicWidgetsController
}

func NewModule(
	database *mongo.Database,
	clinicsService *clinics.ClinicsService,
	agentsService *clinicagents.ClinicAgentsService,
	membershipsService *clinicmemberships.ClinicMembershipService,
	appointmentsService *appointments.AppointmentService,
	clinicServicesService *clinicservices.ClinicServicesService,
) *ClinicWidgetsModule {
	widgetRepository := repository.NewClinicWidgetRepository(database)

	widgetService := NewClinicWidgetsService(widgetRepository, clinicsService, agentsService, membershipsService, appointmentsService, clinicServicesService)

	widgetController := NewClinicWidgetsController(widgetService)

	return &ClinicWidgetsModule{
		Repository: widgetRepository,
		Service:    widgetService,
		Controller: widgetController,
	}
}
