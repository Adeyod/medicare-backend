package clinicservices

import (
	"net/http"
	"strconv"

	"github.com/Adeyod/medicare-backend/internal/middleware"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-services/dto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/response"
	"github.com/Adeyod/medicare-backend/pkg/validation"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type ClinicServicesController struct {
	service *ClinicServicesService
}

func NewClinicServicesController(
	clinicService *ClinicServicesService,
) *ClinicServicesController {
	return &ClinicServicesController{
		service: clinicService,
	}
}

func (controller *ClinicServicesController) CreateClinicService(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not authorized to access this resources."))
		c.Abort()
		return
	}

	var input dto.CreateClinicServiceDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	result, err := controller.service.CreateClinicService(
		c.Request.Context(), clinicContext.ClinicID, clinicContext.UserID, input,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.Response{
		Status:  http.StatusCreated,
		Success: true,
		Message: "Clinic service created successfully.",
		Data:    result,
	})
}

func (controller *ClinicServicesController) FindClinicServicesByClinicID(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not authorized to access this resource."))
		c.Abort()
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "i"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "i"))

	services, total, err := controller.service.FindClinicServicesByClinicID(
		c.Request.Context(),
		clinicContext.ClinicID,
		page,
		limit,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic services retrieved successfully.",
		Data: gin.H{
			"services": services,
			"page":     page,
			"limit":    limit,
			"total":    total,
		},
	})
}

func (controller *ClinicServicesController) FindClinicServiceByID(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not authorized to access this resource."))
		c.Abort()
		return
	}

	serviceID, err := bson.ObjectIDFromHex(c.Param("serviceId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic service ID"))
		c.Abort()
		return
	}

	result, err := controller.service.FindClinicServiceByServiceID(
		c.Request.Context(),
		clinicContext.ClinicID,
		serviceID,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic service retrieved successfully.",
		Data:    result,
	})
}

func (controller *ClinicServicesController) UpdateClinicService(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not authorized to access this resource."))
		c.Abort()
		return
	}

	serviceID, err := bson.ObjectIDFromHex(c.Param("serviceId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic service ID"))
		c.Abort()
		return
	}

	var input dto.UpdateClinicServiceDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	result, err := controller.service.UpdateClinicService(
		c.Request.Context(),
		clinicContext.ClinicID,
		serviceID,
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
		Message: "Clinic service updated successfully.",
		Data:    result,
	})
}

func (controller *ClinicServicesController) UpdateClinicServiceStatus(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not authorized to access this resource."))
		c.Abort()
		return
	}

	serviceID, err := bson.ObjectIDFromHex(c.Param("serviceId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic service ID"))
		c.Abort()
		return
	}

	var input dto.UpdateClinicServiceStatusDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	result, err := controller.service.UpdateClinicServiceStatus(
		c.Request.Context(),
		clinicContext.ClinicID,
		serviceID,
		input.IsActive,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic service status updated successfully.",
		Data:    result,
	})
}

func (controller *ClinicServicesController) DeleteClinicService(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not authorized to access this resource."))
		c.Abort()
		return
	}

	serviceID, err := bson.ObjectIDFromHex(c.Param("serviceId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic service ID"))
		c.Abort()
		return
	}
	if err := controller.service.DeleteClinicService(
		c.Request.Context(),
		clinicContext.ClinicID,
		serviceID,
	); err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic service deleted successfully.",
	})
}

// Public endpoint: returns only active services belonging to an active clinic.
// This endpoint is intended for public discovery, not service management.
func (controller *ClinicServicesController) FindPublicServices(c *gin.Context) {
	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic ID."))
		c.Abort()
		return
	}

	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		limit = 10
	}

	services, err := controller.service.FindActiveClinicServiceByClinicID(
		c.Request.Context(),
		clinicID,
		page,
		limit,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Available clinic services retrieved successfully.",
		Data:    services,
	})
}
