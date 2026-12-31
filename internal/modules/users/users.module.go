package users

import (
	"github.com/Adeyod/medicare-backend/internal/modules/users/repository"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type UsersModule struct {
	Service    *UsersService
	Repository *repository.UsersRepository
}

func NewModule(
	database *mongo.Database,
) *UsersModule {
	usersRepository := repository.NewUsersRepository(database)

	usersService := NewUsersService(usersRepository)

	return &UsersModule{
		Service:    usersService,
		Repository: usersRepository,
	}
}
