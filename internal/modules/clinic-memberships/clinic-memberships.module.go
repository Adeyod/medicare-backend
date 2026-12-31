package clinicmemberships

import (
	repository "github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships/repository"
	clinicmodule "github.com/Adeyod/medicare-backend/internal/modules/clinics"
	doctorsmodule "github.com/Adeyod/medicare-backend/internal/modules/doctors"
	usersmodule "github.com/Adeyod/medicare-backend/internal/modules/users"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClinicMembershipsModule struct {
	Service    *ClinicMembershipService
	Repository *repository.ClinicMembershipRepository
	Controller *ClinicMembershipsController
}

func NewModule(
	database *mongo.Database,
	usersService *usersmodule.UsersService,
	clinicsService *clinicmodule.ClinicsService,
	doctorsService *doctorsmodule.DoctorsService,
) *ClinicMembershipsModule {
	membershipRepository := repository.NewClinicMembershipRepository(database)

	membershipService := NewClinicMembershipService(
		membershipRepository,
		usersService, clinicsService, doctorsService,
	)

	controller := NewClinicMembershipsController(membershipService)

	return &ClinicMembershipsModule{
		Service:    membershipService,
		Repository: membershipRepository,
		Controller: controller,
	}
}
