package routes

import (
	"github.com/Adeyod/medicare-backend/internal/middleware"
	clinicaccess "github.com/Adeyod/medicare-backend/internal/modules/clinic-access"
	clinicservices "github.com/Adeyod/medicare-backend/internal/modules/clinic-services"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.RouterGroup,
	controller *clinicservices.ClinicServicesController,
	jwtMiddleware *middleware.JwtMiddleware,
	clinicContextMiddleware *middleware.ClinicContextMiddleware,
	clinicPermissionMiddleware *middleware.ClinicPermissionMiddleware,
) {

	publicRoutes := router.Group("/public/clinics")

	publicRoutes.GET("/:clinicId/services", controller.FindPublicServices)

	routes := router.Group("/clinic/:clinicId/services")

	routes.Use(jwtMiddleware.Handle())
	routes.Use(clinicContextMiddleware.Handle())

	routes.POST(
		"/create-service",
		clinicPermissionMiddleware.Require(clinicaccess.ServicesManagePermission),
		controller.CreateClinicService,
	)

	routes.GET(
		"/find-services",
		clinicPermissionMiddleware.Require(clinicaccess.ServicesReadPermission),
		controller.FindClinicServicesByClinicID,
	)

	routes.GET(
		"/find-service/:serviceId",
		clinicPermissionMiddleware.Require(clinicaccess.ServicesReadPermission),
		controller.FindClinicServiceByID,
	)

	routes.PATCH(
		"/update-service/:serviceId",
		clinicPermissionMiddleware.Require(clinicaccess.ServicesManagePermission),
		controller.UpdateClinicService,
	)

	routes.PATCH(
		"/update-service-status/:serviceId",
		clinicPermissionMiddleware.Require(clinicaccess.ServicesManagePermission),
		controller.UpdateClinicServiceStatus,
	)

	routes.DELETE(
		"/delete-service/:serviceId",
		clinicPermissionMiddleware.Require(clinicaccess.ServicesManagePermission),
		controller.DeleteClinicService,
	)
}
