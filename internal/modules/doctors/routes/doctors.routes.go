package routes

import (
	"github.com/Adeyod/medicare-backend/internal/middleware"
	"github.com/Adeyod/medicare-backend/internal/modules/doctors"
	userschema "github.com/Adeyod/medicare-backend/internal/modules/users/schema"
	"github.com/gin-gonic/gin"
)

func RegisterDoctorRoutes(
	router *gin.RouterGroup,
	controller *doctors.DoctorsController,
	jwtMiddleware *middleware.JwtMiddleware,
	platformRoleMiddleware *middleware.PlatformRoleMiddleware,
) {
	doctorRoutes := router.Group("/doctors")
	doctorRoutes.Use(jwtMiddleware.Handle())

	doctorRoutes.POST("/create-doctor-profile", controller.CreateDoctorProfile)
	doctorRoutes.GET("/get-my-doctor-profile", controller.FindMyDoctorProfile)
	doctorRoutes.PATCH("/update-my-doctor-profile", controller.UpdateMyDoctorProfile)
	doctorRoutes.DELETE("/remove-my-specialization/:specialization", controller.RemoveMySpecialization)

	platformDoctorRoutes := doctorRoutes.Group("")
	platformDoctorRoutes.Use(platformRoleMiddleware.Require(string(userschema.AdminRole)))
	platformDoctorRoutes.GET("/get-doctor-profile-by-doctorId/:doctorId", controller.FindDoctorProfileByID)
}
