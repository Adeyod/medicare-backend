package routes

import (
	"github.com/Adeyod/medicare-backend/internal/middleware"
	clinicaccess "github.com/Adeyod/medicare-backend/internal/modules/clinic-access"
	clinicwidgets "github.com/Adeyod/medicare-backend/internal/modules/clinic-widgets"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.RouterGroup,
	controller *clinicwidgets.ClinicWidgetsController,
	jwtMiddleware *middleware.JwtMiddleware,
	clinicContextMiddleware *middleware.ClinicContextMiddleware,
	clinicPermissionMiddleware *middleware.ClinicPermissionMiddleware,
) {
	// Public widget routes.
	publicRoutes := router.Group("/public/widgets")

	publicRoutes.GET(
		"/find-widget-by-publicId/:publicId",
		controller.FindPublicClinicWidget,
	)

	publicRoutes.GET("/find-doctors-by-publicId/:publicId", controller.FindPublicDoctors)
	publicRoutes.GET("/:publicId/available-slots", controller.ListPublicAvailableSlots)
	publicRoutes.POST("/:publicId/check-availability", controller.CheckPublicAppointmentAvailability)
	publicRoutes.POST("/:publicId/book-appointment", controller.CreatePublicAppointment)
	publicRoutes.GET("/:publicId/services", controller.FindPublicServices)
	publicRoutes.GET("/:publicId/services/:serviceId/doctors", controller.FindPublicDoctorsByService)
	publicRoutes.GET("/:publicId/services/:serviceId/available-slots", controller.ListPublicServiceAvailableSlots)

	routes := router.Group("/clinic/:clinicId/widgets")

	routes.Use(jwtMiddleware.Handle())
	routes.Use(clinicContextMiddleware.Handle())

	routes.POST(
		"/create-clinic-widget",
		clinicPermissionMiddleware.Require(clinicaccess.WidgetsManagePermission),
		controller.CreateClinicWidget,
	)

	routes.GET(
		"/find-widgets-by-clinicId",
		clinicPermissionMiddleware.Require(clinicaccess.WidgetsReadPermission),
		controller.FindClinicWidgetsByClinicID,
	)

	routes.GET(
		"/find-widget-by-id/:widgetId",
		clinicPermissionMiddleware.Require(clinicaccess.WidgetsReadPermission),
		controller.FindClinicWidgetByID,
	)

	routes.PATCH(
		"/update-widget-by-widgetId/:widgetId",
		clinicPermissionMiddleware.Require(clinicaccess.WidgetsManagePermission),
		controller.UpdateClinicWidget,
	)

	routes.PATCH(
		"/update-widget-status-by-widgetId/:widgetId",
		clinicPermissionMiddleware.Require(clinicaccess.WidgetsManagePermission),
		controller.UpdateClinicWidgetStatus,
	)

	routes.DELETE(
		"/delete-widget/:widgetId",
		clinicPermissionMiddleware.Require(
			clinicaccess.WidgetsManagePermission,
		),
		controller.DeleteClinicWidget,
	)
}
