package middleware

import (
	"strings"

	authcontext "github.com/Adeyod/medicare-backend/internal/auth-context"
	refreshtoken "github.com/Adeyod/medicare-backend/internal/modules/refresh-token"
	"github.com/Adeyod/medicare-backend/pkg/crypto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/jwt"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type RefreshTokenMiddleware struct {
	jwtService          *jwt.JwtService
	refreshTokenService *refreshtoken.RefreshTokenService
}

func NewRefreshTokenMiddleware(
	jwtService *jwt.JwtService,
	refreshTokenService *refreshtoken.RefreshTokenService,
) *RefreshTokenMiddleware {
	return &RefreshTokenMiddleware{
		jwtService:          jwtService,
		refreshTokenService: refreshTokenService,
	}
}

func (middleware *RefreshTokenMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		refreshToken := strings.TrimSpace(c.GetHeader("x-refresh-token"))

		if refreshToken == "" {
			c.Error(apperrors.Unauthorized("Refresh token is required."))
			c.Abort()
			return
		}

		claims, err := middleware.jwtService.Verify(refreshToken)

		if err != nil {
			c.Error(apperrors.Unauthorized("Invalid or expired refresh token"))
			c.Abort()
			return
		}

		sub, ok := claims["sub"].(string)

		if !ok || sub == "" {
			c.Error(apperrors.Unauthorized("Invalid refresh token."))
			c.Abort()
			return
		}

		userID, err := bson.ObjectIDFromHex(sub)

		if err != nil {
			c.Error(apperrors.Unauthorized("Invalid refresh token."))
			c.Abort()
			return
		}

		refreshTokenDocument, err := middleware.refreshTokenService.FindRefreshTokenByUserID(
			c,
			userID,
		)

		if err != nil {
			c.Error(err)
			c.Abort()
			return
		}

		if !crypto.CompareHash(refreshToken, refreshTokenDocument.Token) {
			c.Error(apperrors.Unauthorized("Invalid refresh token."))
			c.Abort()
			return
		}

		email, ok := claims["email"].(string)

		if !ok || email == "" {
			c.Error(apperrors.Unauthorized("Invalid refresh token"))
			c.Abort()
			return
		}

		c.Set("currentUser", &authcontext.CurrentUser{
			Sub:   userID,
			Email: email,
			Role:  string(refreshTokenDocument.Role),
		})

		c.Next()
	}
}
