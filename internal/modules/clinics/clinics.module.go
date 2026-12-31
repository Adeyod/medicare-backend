package clinics

import (
	"github.com/Adeyod/medicare-backend/internal/modules/clinics/repository"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClinicsModule struct {
	Repository *repository.ClinicRepository
	Service    *ClinicsService
	Controller *ClinicsController
}

func NewModule(database *mongo.Database) *ClinicsModule {
	clinicRepository := repository.NewClinicRepository(database)

	clinicService := NewClinicsService(clinicRepository)

	clinicController := NewClinicsController(clinicService)

	return &ClinicsModule{
		Repository: clinicRepository,
		Service:    clinicService,
		Controller: clinicController,
	}
}
