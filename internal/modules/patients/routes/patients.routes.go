package routes

import (
	"github.com/Adeyod/medicare-backend/internal/middleware"
	controller "github.com/Adeyod/medicare-backend/internal/modules/patients"
	userschema "github.com/Adeyod/medicare-backend/internal/modules/users/schema"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.RouterGroup,
	controller *controller.PatientsController,
	jwtMiddleware *middleware.JwtMiddleware,
) {
	patientRoutes := router.Group("/patients")

	patientRoutes.Use(jwtMiddleware.Handle())
	patientRoutes.Use(
		middleware.RequireRole(string(userschema.PatientRole)),
	)

	patientRoutes.POST(
		"/create-my-patient-profile", controller.CreateMyProfile,
	)

	patientRoutes.GET(
		"/get-my-patient-profile", controller.FindMyProfile,
	)

	patientRoutes.PATCH(
		"/update-my-patient-profile", controller.UpdateMyProfile,
	)
}
