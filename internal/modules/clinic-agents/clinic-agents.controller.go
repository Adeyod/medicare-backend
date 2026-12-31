package clinicagents

import (
	"net/http"
	"strconv"

	"github.com/Adeyod/medicare-backend/internal/middleware"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-agents/dto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/response"
	"github.com/Adeyod/medicare-backend/pkg/validation"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type ClinicAgentsController struct {
	service *ClinicAgentsService
}

func NewClinicAgentsController(
	service *ClinicAgentsService,
) *ClinicAgentsController {
	return &ClinicAgentsController{
		service: service,
	}
}

func (controller *ClinicAgentsController) CreateClinicAgent(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)

	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not authorized to access this page."))
		c.Abort()
		return
	}

	var input dto.CreateClinicAgentDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	agent, err := controller.service.Create(
		c.Request.Context(),
		clinicContext.ClinicID,
		clinicContext.UserID,
		input,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.Response{
		Status:  http.StatusCreated,
		Success: true,
		Message: "AI agent created successfully.",
		Data:    agent,
	})
}

func (controller *ClinicAgentsController) FindAgentsByClinicID(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)

	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not authorized to access this resource."))
		c.Abort()
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	agents, total, err := controller.service.FindByClinicID(
		c.Request.Context(),
		clinicContext.ClinicID,
		page, limit,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic AI agents retrieved successfully.",
		Data: gin.H{
			"agents": agents,
			"page":   page,
			"limit":  limit,
			"total":  total,
		},
	})
}

func (controller *ClinicAgentsController) FindAgentByID(
	c *gin.Context,
) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not authorized to access this resource."))
		c.Abort()
		return
	}

	agentID, err := bson.ObjectIDFromHex(c.Param("agentId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid AI agent ID"))
		c.Abort()
		return
	}

	agent, err := controller.service.FindByID(
		c.Request.Context(),
		clinicContext.ClinicID,
		agentID,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "AI agent retrieved successfully.",
		Data:    agent,
	})
}

func (controller *ClinicAgentsController) UpdateAnAgent(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not autorized to access this resources."))
		c.Abort()
		return
	}

	agentID, err := bson.ObjectIDFromHex(c.Param("agentId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid agent ID"))
		c.Abort()
		return
	}

	var input dto.UpdateClinicAgentDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	agent, err := controller.service.Update(
		c.Request.Context(),
		clinicContext.ClinicID,
		agentID,
		input,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "AI agent updated successfully.",
		Data:    agent,
	})
}

func (controller *ClinicAgentsController) UpdateAgentStatus(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not autorized to access this resources."))
		c.Abort()
		return
	}

	agentID, err := bson.ObjectIDFromHex(c.Param("agentId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid agent ID."))
		c.Abort()
		return
	}

	var input dto.UpdateClinicAgentStatusDto
	if err := c.ShouldBindBodyWithJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	agent, err := controller.service.UpdateStatus(
		c.Request.Context(),
		clinicContext.ClinicID,
		agentID,
		input.Status,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "AI agent status updated successfully.",
		Data:    agent,
	})
}

func (controller *ClinicAgentsController) DeleteAnAgent(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)

	agentID, err := bson.ObjectIDFromHex(c.Param("agentId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid AI agent ID."))
		c.Abort()
		return
	}

	if err := controller.service.Delete(
		c.Request.Context(),
		clinicContext.ClinicID,
		agentID,
	); err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "AI agent deleted successfully.",
	})
}
