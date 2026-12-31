package routes

import (
	"github.com/Adeyod/medicare-backend/internal/middleware"
	clinicaccess "github.com/Adeyod/medicare-backend/internal/modules/clinic-access"
	knowledgebase "github.com/Adeyod/medicare-backend/internal/modules/knowledge-base"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.RouterGroup,
	controller *knowledgebase.KnowledgeBaseController,
	jwtMiddleware *middleware.JwtMiddleware,
	clinicContextMiddleware *middleware.ClinicContextMiddleware,
	clinicPermissionMiddleware *middleware.ClinicPermissionMiddleware,
) {
	routes := router.Group("/clinic/:clinicId/knowledge-base")

	routes.Use(jwtMiddleware.Handle())
	routes.Use(clinicContextMiddleware.Handle())

	routes.POST(
		"/sources/create-source",
		clinicPermissionMiddleware.Require(clinicaccess.KnowledgeManagePermission),
		controller.CreateSource,
	)

	routes.PUT(
		"/sources/update-source/:sourceId",
		clinicPermissionMiddleware.Require(clinicaccess.KnowledgeManagePermission),
		controller.UpdateSource,
	)

	routes.GET(
		"/sources/list-sources",
		clinicPermissionMiddleware.Require(clinicaccess.KnowledgeReadPermission),
		controller.ListSources,
	)

	routes.GET(
		"/sources/get-source-by-sourceId/:sourceId",
		clinicPermissionMiddleware.Require(clinicaccess.KnowledgeReadPermission),
		controller.FindSource,
	)

	routes.DELETE(
		"/sources/delete-source/:sourceId",
		clinicPermissionMiddleware.Require(clinicaccess.KnowledgeManagePermission),
		controller.DeleteSource,
	)

	routes.POST("/search",
		clinicPermissionMiddleware.Require(clinicaccess.KnowledgeReadPermission),
		controller.SearchKnowledge,
	)
}
