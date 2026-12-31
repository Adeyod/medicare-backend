package routes

import (
	"github.com/Adeyod/medicare-backend/internal/middleware"
	clinicaccess "github.com/Adeyod/medicare-backend/internal/modules/clinic-access"
	clinicmemberships "github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships"
	"github.com/gin-gonic/gin"
)

func RegisterClinicMembershipRoutes(
	router *gin.RouterGroup,
	controller *clinicmemberships.ClinicMembershipsController,
	jwtMiddleware *middleware.JwtMiddleware,
	clinicContextMiddleware *middleware.ClinicContextMiddleware,
	permissionMiddleware *middleware.ClinicPermissionMiddleware,
) {
	routes := router.Group("/clinics")

	routes.Use(jwtMiddleware.Handle())
	routes.GET("/members/get-accessible-clinics", controller.FindAccessibleClinics)
	routes.Use(clinicContextMiddleware.Handle())

	routes.POST(
		"/:clinicId/members/add-member",
		permissionMiddleware.Require(clinicaccess.MembersManagePermission),
		controller.AddMember,
	)

	routes.GET(
		"/:clinicId/members/find-members",
		permissionMiddleware.Require(clinicaccess.MembersReadPermission),
		controller.FindMembers,
	)

	routes.GET("/:clinicId/members/:membershipId",
		permissionMiddleware.Require(clinicaccess.MembersReadPermission),
		controller.FindMemberByID)

	routes.GET("/:clinicId/members/search-users",
		permissionMiddleware.Require(clinicaccess.MembersManagePermission),
		controller.SearchUsers,
	)

	routes.PATCH(
		"/:clinicId/members/:membershipId/revoke-membership",
		permissionMiddleware.Require(clinicaccess.MembersManagePermission),
		controller.RevokeMembership,
	)

	routes.PATCH(
		"/:clinicId/members/:membershipId/activate-membership",
		permissionMiddleware.Require(clinicaccess.MembersManagePermission),
		controller.ActivateMembership,
	)

	doctorRoutes := router.Group("/clinics/:clinicId/doctors")
	doctorRoutes.Use(jwtMiddleware.Handle())
	doctorRoutes.Use(clinicContextMiddleware.Handle())

	doctorRoutes.GET(
		"/find-doctors",
		permissionMiddleware.Require(clinicaccess.MembersReadPermission),
		controller.FindClinicDoctors,
	)

	doctorRoutes.GET(
		"/find-single-doctor/:doctorId",
		permissionMiddleware.Require(clinicaccess.MembersReadPermission),
		controller.FindClinicDoctorByID,
	)
}
