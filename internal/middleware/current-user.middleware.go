package middleware

import (
	authcontext "github.com/Adeyod/medicare-backend/internal/auth-context"
	"github.com/gin-gonic/gin"
)

func GetCurrentUser(c *gin.Context) *authcontext.CurrentUser {
	value, exists := c.Get("currentUser")

	if !exists {
		return nil
	}

	user, ok := value.(*authcontext.CurrentUser)

	if !ok {
		return nil
	}

	return user
}
