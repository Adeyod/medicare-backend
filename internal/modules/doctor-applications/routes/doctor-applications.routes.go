package routes

import (
	"github.com/Adeyod/medicare-backend/internal/middleware"
	doctorapplications "github.com/Adeyod/medicare-backend/internal/modules/doctor-applications"
	userschema "github.com/Adeyod/medicare-backend/internal/modules/users/schema"
	"github.com/gin-gonic/gin"
)

func RegisterDoctorApplicationRoutes(
	api *gin.RouterGroup,
	applicationController *doctorapplications.DoctorApplicationsController,
	jwtMiddleware *middleware.JwtMiddleware,
	platformRoleMiddleware *middleware.PlatformRoleMiddleware,
) {
	routes := api.Group("/doctor-applications")

	routes.Use(jwtMiddleware.Handle())

	// Authenticated user endpoints.
	routes.POST(
		"/create-application",
		applicationController.CreateApplication,
	)

	routes.GET(
		"/find-my-application",
		applicationController.FindMyApplication,
	)

	// Platform administrator endpoints.
	routes.GET(
		"/find-all-applications",
		platformRoleMiddleware.Require(string(userschema.AdminRole)),
		applicationController.FindAllApplications,
	)

	routes.GET(
		"/find-application-by-id/:applicationId",
		platformRoleMiddleware.Require(string(userschema.AdminRole)),
		applicationController.FindApplicationByID,
	)

	routes.PATCH(
		"/:applicationId/review-application",
		platformRoleMiddleware.Require(string(userschema.AdminRole)),
		applicationController.ReviewApplication,
	)
}
