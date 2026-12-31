package clinicpatients

import (
	repository "github.com/Adeyod/medicare-backend/internal/modules/clinic-patients/repository"
	clinics "github.com/Adeyod/medicare-backend/internal/modules/clinics"
	users "github.com/Adeyod/medicare-backend/internal/modules/users"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClinicPatientModule struct {
	Repository *repository.ClinicPatientRepository
	Service    *ClinicPatientsService
	Controller *ClinicPatientsController
}

func NewModule(
	database *mongo.Database,
	usersService *users.UsersService,
	clinicsService *clinics.ClinicsService,
) *ClinicPatientModule {
	clinicPatientRepository := repository.NewClinicPatientRepository(database)

	clinicPatientsService := NewClinicPatientsService(
		clinicPatientRepository,
		usersService,
		clinicsService,
	)

	clinicPatientsController := NewClinicPatientsController(
		clinicPatientsService,
	)

	return &ClinicPatientModule{
		Service:    clinicPatientsService,
		Repository: clinicPatientRepository,
		Controller: clinicPatientsController,
	}
}
