package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Adeyod/medicare-backend/internal/middleware"
	clinicsmodule "github.com/Adeyod/medicare-backend/internal/modules/clinics"
)

func RegisterClinicRoutes(
	router *gin.RouterGroup,
	controller *clinicsmodule.ClinicsController,
	jwtMiddleware *middleware.JwtMiddleware,
) {
	clinicRoutes := router.Group("/clinics")

	clinicRoutes.Use(jwtMiddleware.Handle())

	clinicRoutes.POST("create-clinic", controller.CreateClinic)
	clinicRoutes.GET("get-my-clinics", controller.FindMyClinics)
	clinicRoutes.GET("get-clinic-by-id/:clinicId", controller.FindByID)
	clinicRoutes.PATCH("update-clinic/:clinicId", controller.UpdateClinic)
	clinicRoutes.DELETE("delete-clinic/:clinicId", controller.DeleteClinic)
}
