package middleware

import "github.com/gin-gonic/gin"

type PlatformRoleMiddleware struct{}

func NewPlatformRoleMiddleware() *PlatformRoleMiddleware {
	return &PlatformRoleMiddleware{}
}

func (middleware *PlatformRoleMiddleware) Require(
	allowedRoles ...string,
) gin.HandlerFunc {
	return RequireRole(allowedRoles...)
}
