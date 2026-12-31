package patients

import (
	"github.com/Adeyod/medicare-backend/internal/modules/patients/repository"
	"github.com/Adeyod/medicare-backend/internal/modules/users"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type PatientModule struct {
	Service    *PatientsService
	Repository *repository.PatientProfileRepository
	Controller *PatientsController
}

func NewModule(
	database *mongo.Database,
	usersService *users.UsersService,
) *PatientModule {
	patientProfileRepository := repository.NewPatientProfileRepository(
		database,
	)

	patientProfileService := NewPatientsService(patientProfileRepository, usersService)

	patientProfileController := NewPatientsController(patientProfileService)

	return &PatientModule{
		Service:    patientProfileService,
		Repository: patientProfileRepository,
		Controller: patientProfileController,
	}
}
