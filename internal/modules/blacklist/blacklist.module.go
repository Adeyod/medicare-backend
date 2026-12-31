package blacklist

import (
	"github.com/Adeyod/medicare-backend/internal/modules/blacklist/repository"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type BlacklistModule struct {
	Repository *repository.BlacklistRepository
	Service    *BlacklistService
}

func NewModule(database *mongo.Database) *BlacklistModule {
	blacklistRepository := repository.NewBlacklistRepository(database)

	blacklistService := NewBlacklistService(blacklistRepository)

	return &BlacklistModule{
		Repository: blacklistRepository,
		Service:    blacklistService,
	}
}
