package middleware

import (
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/gin-gonic/gin"
)

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := GetCurrentUser(c)

		if user == nil {
			c.Error(apperrors.Unauthorized("Authentication required."))
			c.Abort()
			return
		}

		for _, role := range allowedRoles {
			if user.Role == role {
				c.Next()
				return
			}
		}

		c.Error(apperrors.Forbidden(
			"You are not allowed to access this resource.",
		))
		c.Abort()
	}
}
