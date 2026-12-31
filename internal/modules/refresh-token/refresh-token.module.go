package refreshtoken

import (
	"github.com/Adeyod/medicare-backend/internal/modules/refresh-token/repository"
	"github.com/Adeyod/medicare-backend/pkg/jwt"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type RefreshTokenModule struct {
	Service    *RefreshTokenService
	Repository *repository.RefreshTokenRepository
}

func NewModule(
	database *mongo.Database,
	jwtService *jwt.JwtService,
) *RefreshTokenModule {
	refreshTokenRepository := repository.NewRefreshTokenRepository(database)

	refreshTokenService := NewRefreshTokenService(
		jwtService,
		refreshTokenRepository,
	)
	return &RefreshTokenModule{
		Service:    refreshTokenService,
		Repository: refreshTokenRepository,
	}
}
