package routes

import (
	"github.com/Adeyod/medicare-backend/internal/middleware"
	clinicaccess "github.com/Adeyod/medicare-backend/internal/modules/clinic-access"
	clinicagents "github.com/Adeyod/medicare-backend/internal/modules/clinic-agents"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.RouterGroup,
	controller *clinicagents.ClinicAgentsController,
	jwtMiddleware *middleware.JwtMiddleware,
	clinicContextMiddleware *middleware.ClinicContextMiddleware,
	clinicPermissionMiddleware *middleware.ClinicPermissionMiddleware,
) {
	routes := router.Group("/clinic/:clinicId/agents")

	routes.Use(jwtMiddleware.Handle())
	routes.Use(clinicContextMiddleware.Handle())

	routes.POST(
		"/create-agent",
		clinicPermissionMiddleware.Require(clinicaccess.AgentsManagePermission),
		controller.CreateClinicAgent,
	)

	routes.GET(
		"/find-agents-by-clinicId",
		clinicPermissionMiddleware.Require(clinicaccess.AgentsReadPermission),
		controller.FindAgentsByClinicID,
	)

	routes.GET(
		"/find-agent-by-agentId/:agentId",
		clinicPermissionMiddleware.Require(clinicaccess.AgentsReadPermission),
		controller.FindAgentByID,
	)

	routes.PATCH(
		"/update-agent/:agentId",
		clinicPermissionMiddleware.Require(clinicaccess.AgentsManagePermission),
		controller.UpdateAnAgent,
	)

	routes.PATCH(
		"/update-agent-status/:agentId",
		clinicPermissionMiddleware.Require(clinicaccess.AgentsManagePermission),
		controller.UpdateAgentStatus,
	)

	routes.DELETE(
		"/delete-agent/:agentId",
		clinicPermissionMiddleware.Require(clinicaccess.AgentsManagePermission),
		controller.DeleteAnAgent,
	)
}
