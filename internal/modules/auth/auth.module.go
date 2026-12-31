package auth

import (
	blacklistmodule "github.com/Adeyod/medicare-backend/internal/modules/blacklist"
	"github.com/Adeyod/medicare-backend/internal/modules/mail"
	refreshtoken "github.com/Adeyod/medicare-backend/internal/modules/refresh-token"
	"github.com/Adeyod/medicare-backend/internal/modules/token"
	"github.com/Adeyod/medicare-backend/internal/modules/users"
	"github.com/Adeyod/medicare-backend/pkg/jwt"
)

type AuthModule struct {
	Controller *AuthController
	Service    *AuthService
}

func NewModule(
	usersModule *users.UsersModule,
	mailModule *mail.MailModule,
	tokenModule *token.TokenModule,
	refreshTokenModule *refreshtoken.RefreshTokenModule,
	blacklistModule *blacklistmodule.BlacklistModule,
	jwtService *jwt.JwtService,
) *AuthModule {

	authService := NewAuthService(
		usersModule.Service,
		mailModule.Service,
		jwtService,
		tokenModule.Service,
		refreshTokenModule.Service,
		blacklistModule.Service,
	)

	authController := NewAuthController(authService)

	return &AuthModule{
		Controller: authController,
		Service:    authService,
	}
}
