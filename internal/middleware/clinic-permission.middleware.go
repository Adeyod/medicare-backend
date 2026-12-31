package middleware

import (
	clinicaccess "github.com/Adeyod/medicare-backend/internal/modules/clinic-access"
	memberschema "github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships/schema"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/gin-gonic/gin"
)

type ClinicPermissionChecker interface {
	HasPermission(
		role memberschema.ClinicMemberRole,
		permission clinicaccess.ClinicPermission,
	) bool
}

type ClinicPermissionMiddleware struct {
	accessService ClinicPermissionChecker
}

func NewClinicPermissionMiddleware(
	accessService ClinicPermissionChecker,
) *ClinicPermissionMiddleware {
	return &ClinicPermissionMiddleware{
		accessService: accessService,
	}
}

func (middleware *ClinicPermissionMiddleware) Require(
	permission clinicaccess.ClinicPermission,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		clinicContext := GetClinicContext(c)

		if clinicContext == nil {
			c.Error(apperrors.Forbidden("Clinic context is required."))
			c.Abort()
			return
		}

		role := memberschema.ClinicMemberRole(clinicContext.Role)

		if !middleware.accessService.HasPermission(role, permission) {
			c.Error(apperrors.Forbidden(
				"You do not have permission to perform this action.",
			))
			c.Abort()
			return
		}

		c.Next()
	}
}
