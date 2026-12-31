package clinicconversations

import (
	"net/http"

	"github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/dto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/response"
	"github.com/Adeyod/medicare-backend/pkg/validation"
	"github.com/gin-gonic/gin"
)

type ClinicConversationsController struct {
	service *ClinicConversationsService
}

func NewClinicConversationsController(
	service *ClinicConversationsService,
) *ClinicConversationsController {
	return &ClinicConversationsController{
		service: service,
	}
}

func (controller *ClinicConversationsController) SendPublicMessage(
	c *gin.Context,
) {
	publicID := c.Param("publicId")

	if publicID == "" {
		c.Error(apperrors.BadRequest("Widget public ID is required."))
		c.Abort()
		return
	}

	var input dto.SendPublicMessageDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	isNewConversation := input.ConversationID == ""

	result, err := controller.service.SendPublicMessage(
		c.Request.Context(),
		publicID,
		c.GetHeader("Origin"),
		input,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	status := http.StatusOK
	message := "Message sent successfully."

	if isNewConversation {
		status = http.StatusCreated
		message = "Conversation started successfully."
	}

	c.JSON(status, response.Response{
		Status:  status,
		Success: true,
		Message: message,
		Data:    result,
	})
}
