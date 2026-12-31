package doctors

import (
	"github.com/Adeyod/medicare-backend/internal/modules/doctors/repository"
	usersmodule "github.com/Adeyod/medicare-backend/internal/modules/users"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type DoctorsModule struct {
	Service    *DoctorsService
	Repository *repository.DoctorProfileRepository
	Controller *DoctorsController
}

func NewModule(
	database *mongo.Database,
	usersService *usersmodule.UsersService,
) *DoctorsModule {
	doctorRepository := repository.NewDoctorProfileRepository(database)
	doctorService := NewDoctorsService(doctorRepository, usersService)
	doctorController := NewDoctorsController(doctorService)

	return &DoctorsModule{
		Service:    doctorService,
		Repository: doctorRepository,
		Controller: doctorController,
	}
}
