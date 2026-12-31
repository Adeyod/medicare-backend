package middleware

import (
	"strings"

	authcontext "github.com/Adeyod/medicare-backend/internal/auth-context"
	blacklistmodule "github.com/Adeyod/medicare-backend/internal/modules/blacklist"
	"github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/jwt"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type JwtMiddleware struct {
	jwtService       *jwt.JwtService
	blacklistService *blacklistmodule.BlacklistService
}

func NewJwtMiddleware(
	jwtService *jwt.JwtService,
	blacklistService *blacklistmodule.BlacklistService,
) *JwtMiddleware {
	return &JwtMiddleware{
		jwtService:       jwtService,
		blacklistService: blacklistService,
	}
}

func (middleware *JwtMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.Error(errors.Unauthorized("Access token is required."))
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.Error(errors.Unauthorized("Invalid authorization header."))
			c.Abort()
			return
		}

		accessToken := strings.TrimSpace(parts[1])

		if accessToken == "" {
			c.Error(errors.Unauthorized("Access token is required."))
			c.Abort()
			return
		}

		claims, err := middleware.jwtService.Verify(accessToken)

		if err != nil {
			c.Error(errors.Unauthorized("Invalid or expired access token."))
			c.Abort()
			return
		}

		isBlacklisted, err := middleware.blacklistService.IsBlacklisted(
			c.Request.Context(),
			accessToken,
		)
		if err != nil {
			c.Error(err)
			c.Abort()
			return
		}

		if isBlacklisted {
			c.Error(errors.Unauthorized("Access token has been revoked."))
			c.Abort()
			return
		}

		sub, ok := claims["sub"].(string)

		if !ok || sub == "" {
			c.Error(errors.Unauthorized("Invalid access token"))
			c.Abort()
			return
		}

		userID, err := bson.ObjectIDFromHex(sub)

		if err != nil {
			c.Error(errors.Unauthorized(
				"Invalid access token",
			))
			c.Abort()
			return

		}

		role, ok := claims["role"].(string)

		if !ok || role == "" {
			c.Error(errors.Unauthorized("Invalid access token"))
			c.Abort()
			return
		}

		email, ok := claims["email"].(string)

		if !ok || email == "" {
			c.Error(errors.Unauthorized("Invalid access token"))
			c.Abort()
			return

		}

		currentUser := &authcontext.CurrentUser{
			Sub:   userID,
			Email: email,
			Role:  role,
		}

		c.Set("currentUser", currentUser)

		c.Next()
	}
}
