package routes

import (
	clinicconversations "github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.RouterGroup,
	controller *clinicconversations.ClinicConversationsController,
) {
	publicRoutes := router.Group("/public")

	publicRoutes.POST(
		"/widgets/:publicId/messages/send-public-messages",
		controller.SendPublicMessage,
	)
}
