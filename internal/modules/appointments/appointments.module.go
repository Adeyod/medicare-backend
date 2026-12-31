package appointments

import (
	"github.com/Adeyod/medicare-backend/internal/modules/appointments/repository"
	clinicmemberships "github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships"
	clinicpatients "github.com/Adeyod/medicare-backend/internal/modules/clinic-patients"
	clinicservices "github.com/Adeyod/medicare-backend/internal/modules/clinic-services"
	"github.com/Adeyod/medicare-backend/internal/modules/clinics"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type AppointmentsModule struct {
	Repository *repository.AppointmentRepository
	Service    *AppointmentService
	Controller *AppointmentController
}

func NewModule(
	database *mongo.Database,
	clinicsService *clinics.ClinicsService,
	clinicPatientsService *clinicpatients.ClinicPatientsService,
	clinicMembershipService *clinicmemberships.ClinicMembershipService,
	clinicServicesService *clinicservices.ClinicServicesService,
) *AppointmentsModule {
	appointmentRepository := repository.NewAppointmentRepository(
		database,
	)

	appointmentService := NewAppointmentService(
		appointmentRepository,
		clinicsService,
		clinicPatientsService,
		clinicMembershipService,
		clinicServicesService,
	)

	appointmentController := NewAppointmentController(
		appointmentService,
	)

	return &AppointmentsModule{
		Repository: appointmentRepository,
		Service:    appointmentService,
		Controller: appointmentController,
	}
}
