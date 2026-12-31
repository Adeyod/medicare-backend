package routes

import (
	"github.com/Adeyod/medicare-backend/internal/middleware"
	clinicaccess "github.com/Adeyod/medicare-backend/internal/modules/clinic-access"
	clinicpatients "github.com/Adeyod/medicare-backend/internal/modules/clinic-patients"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.RouterGroup,
	controller *clinicpatients.ClinicPatientsController,
	jwtMiddleware *middleware.JwtMiddleware,
	clinicContextMiddleware *middleware.ClinicContextMiddleware,
	clinicPermissionMiddleware *middleware.ClinicPermissionMiddleware,
) {
	routes := router.Group("/clinic/:clinicId/patients")

	routes.Use(jwtMiddleware.Handle())
	routes.Use(clinicContextMiddleware.Handle())

	// Registered patient association.
	routes.POST(
		"/add-registered-patient",
		clinicPermissionMiddleware.Require(clinicaccess.PatientsManagePermission),
		controller.AddRegisteredPatient,
	)

	// Clinic staff manually adding a guest patient.
	routes.POST(
		"/guests",
		clinicPermissionMiddleware.Require(clinicaccess.PatientsManagePermission),
		controller.CreateGuestPatient,
	)

	// Patient directory.
	routes.GET(
		"/find-by-clinic-id",
		clinicPermissionMiddleware.Require(clinicaccess.PatientsReadPermission),
		controller.FindByClinicID,
	)

	// Individual patient record.
	routes.GET(
		"find-by-id/:clinicPatientId",
		clinicPermissionMiddleware.Require(clinicaccess.PatientsReadPermission),
		controller.FindByID,
	)

	// Soft-remove patient association.
	routes.DELETE(
		"remove-patient/:clinicPatientId",
		clinicPermissionMiddleware.Require(clinicaccess.PatientsManagePermission),
		controller.RemovePatient,
	)

}
