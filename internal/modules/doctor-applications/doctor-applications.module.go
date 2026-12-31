package doctorapplications

import (
	"github.com/Adeyod/medicare-backend/internal/modules/doctor-applications/repository"
	usersmodule "github.com/Adeyod/medicare-backend/internal/modules/users"
	"github.com/Adeyod/medicare-backend/pkg/database"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type DoctorApplicationsModule struct {
	Service    *DoctorApplicationsService
	Repository *repository.DoctorApplicationRepository
	Controller *DoctorApplicationsController
}

func NewModule(
	databaseConnection *mongo.Database,
	usersService *usersmodule.UsersService,
	transactionManager *database.TransactionManager,
) *DoctorApplicationsModule {
	applicationRepository := repository.NewDoctorApplicationRepository(
		databaseConnection,
	)

	applicationService := NewDoctorApplicationsService(applicationRepository, usersService, transactionManager)
	applicationController := NewDoctorApplicationsController(applicationService)

	return &DoctorApplicationsModule{
		Service:    applicationService,
		Repository: applicationRepository,
		Controller: applicationController,
	}
}
