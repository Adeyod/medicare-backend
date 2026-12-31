package token

import (
	"github.com/Adeyod/medicare-backend/internal/modules/token/repository"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type TokenModule struct {
	Service    *TokenService
	Repository *repository.TokenRepository
}

func NewModule(
	database *mongo.Database,
) *TokenModule {
	tokenRepository := repository.NewTokenRepository(database)

	tokenService := NewTokenService(tokenRepository)

	return &TokenModule{
		Service:    tokenService,
		Repository: tokenRepository,
	}
}
