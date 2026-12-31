package middleware

import (
	"context"

	authcontext "github.com/Adeyod/medicare-backend/internal/auth-context"
	memberschema "github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships/schema"
	clinicschema "github.com/Adeyod/medicare-backend/internal/modules/clinics/schema"
	userschema "github.com/Adeyod/medicare-backend/internal/modules/users/schema"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const clinicContextKey = "clinicContext"

type ClinicFinder interface {
	FindActiveByID(
		ctx context.Context,
		clinicID bson.ObjectID,
	) (*clinicschema.Clinic, error)
}

type ClinicMembershipFinder interface {
	FindActiveByClinicAndUser(
		ctx context.Context,
		clinicID bson.ObjectID,
		userID bson.ObjectID,
	) (*memberschema.ClinicMembership, error)
}

type ClinicUserFinder interface {
	FindByID(
		ctx context.Context,
		userID bson.ObjectID,
	) (*userschema.User, error)
}

type ClinicContextMiddleware struct {
	clinicsService    ClinicFinder
	membershipService ClinicMembershipFinder
	usersService      ClinicUserFinder
}

func NewClinicContextMiddleware(
	clinicsService ClinicFinder,
	membershipService ClinicMembershipFinder,
	usersService ClinicUserFinder,
) *ClinicContextMiddleware {
	return &ClinicContextMiddleware{
		clinicsService:    clinicsService,
		membershipService: membershipService,
		usersService:      usersService,
	}
}

func GetClinicContext(c *gin.Context) *authcontext.ClinicContext {
	value, exists := c.Get(clinicContextKey)
	if !exists {
		return nil
	}

	clinicContext, ok := value.(*authcontext.ClinicContext)
	if !ok {
		return nil
	}

	return clinicContext
}

func (middleware *ClinicContextMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		currentUser := GetCurrentUser(c)
		if currentUser == nil {
			c.Error(apperrors.Unauthorized("Authentication is required."))
			c.Abort()
			return
		}

		clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))
		if err != nil {
			c.Error(apperrors.BadRequest("Invalid clinic ID."))
			c.Abort()
			return
		}

		ctx := c.Request.Context()

		clinic, err := middleware.clinicsService.FindActiveByID(
			ctx,
			clinicID,
		)
		if err != nil {
			c.Error(err)
			c.Abort()
			return
		}

		user, err := middleware.usersService.FindByID(
			ctx,
			currentUser.Sub,
		)
		if err != nil {
			c.Error(err)
			c.Abort()
			return
		}

		if !user.IsActive {
			c.Error(apperrors.Forbidden("Your account is inactive."))
			c.Abort()
			return
		}

		if !user.IsVerified {
			c.Error(apperrors.Forbidden(
				"Please verify your email before accessing this clinic.",
			))
			c.Abort()
			return
		}

		clinicContext := &authcontext.ClinicContext{
			ClinicID: clinic.ID,
			UserID:   currentUser.Sub,
		}

		if clinic.OwnerID == currentUser.Sub {
			clinicContext.Role = "OWNER"
		} else {
			membership, err := middleware.membershipService.FindActiveByClinicAndUser(
				ctx,
				clinicID,
				currentUser.Sub,
			)
			if err != nil {
				c.Error(err)
				c.Abort()
				return
			}

			clinicContext.MembershipID = membership.ID
			clinicContext.Role = string(membership.Role)
		}

		c.Set(clinicContextKey, clinicContext)
		c.Next()
	}
}
