package routes

import (
	"github.com/Adeyod/medicare-backend/internal/middleware"
	appointments "github.com/Adeyod/medicare-backend/internal/modules/appointments"
	clinicaccess "github.com/Adeyod/medicare-backend/internal/modules/clinic-access"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.RouterGroup,
	controller *appointments.AppointmentController,
	jwtMiddleware *middleware.JwtMiddleware,
	clinicContextMiddleware *middleware.ClinicContextMiddleware,
	clinicPermissionMiddleware *middleware.ClinicPermissionMiddleware,
) {
	routes := router.Group("/clinic/:clinicId/appointments")

	routes.Use(jwtMiddleware.Handle())
	routes.Use(clinicContextMiddleware.Handle())

	// Check appointment availability.
	routes.POST(
		"/check-availability",
		clinicPermissionMiddleware.Require(clinicaccess.AppointmentsReadPermission),
		controller.CheckAvailability,
	)

	routes.GET(
		"/available-slots",
		clinicPermissionMiddleware.Require(clinicaccess.AppointmentsReadPermission),
		controller.ListAvailableSlots,
	)

	// Create an appointment.
	routes.POST(
		"/create-appointment",
		clinicPermissionMiddleware.Require(clinicaccess.AppointmentsManagePermission),
		controller.CreateAppointment,
	)

	// List clinic appointments.
	routes.GET(
		"/list-appointments",
		clinicPermissionMiddleware.Require(clinicaccess.AppointmentsReadPermission),
		controller.FindAppointmentsByClinicID,
	)

	// Find an individual appointment.
	routes.GET(
		"/find-an-appointment/:appointmentId",
		clinicPermissionMiddleware.Require(clinicaccess.AppointmentsReadPermission),
		controller.FindAppointmentByID,
	)

	// Reschedule an appointment.
	routes.PUT(
		"/:appointmentId/reschedule",
		clinicPermissionMiddleware.Require(clinicaccess.AppointmentsManagePermission),
		controller.RescheduleAppointment,
	)

	// Assign a doctor to an appointment.
	routes.PUT(
		"/:appointmentId/assign-doctor",
		clinicPermissionMiddleware.Require(clinicaccess.AppointmentsManagePermission),
		controller.AssignDoctorToAppointment,
	)

	// Update appointment status.
	routes.PATCH(
		"/:appointmentId/status",
		clinicPermissionMiddleware.Require(clinicaccess.AppointmentsManagePermission),
		controller.UpdateAppointmentStatus,
	)
}
