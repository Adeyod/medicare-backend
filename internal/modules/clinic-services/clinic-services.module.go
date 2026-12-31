package clinicservices

import (
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-services/repository"
	clinics "github.com/Adeyod/medicare-backend/internal/modules/clinics"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClinicServicesModule struct {
	Repository *repository.ClinicServiceRepository
	Service    *ClinicServicesService
	Controller *ClinicServicesController
}

func NewModule(
	database *mongo.Database,
	clinicsService *clinics.ClinicsService,
) *ClinicServicesModule {
	serviceRepository := repository.NewClinicServiceRepository(database)

	service := NewClinicServicesService(
		serviceRepository,
		clinicsService,
	)

	controller := NewClinicServicesController(service)

	return &ClinicServicesModule{
		Repository: serviceRepository,
		Service:    service,
		Controller: controller,
	}
}
