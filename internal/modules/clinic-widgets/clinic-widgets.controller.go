package clinicwidgets

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Adeyod/medicare-backend/internal/middleware"
	appointmentsdto "github.com/Adeyod/medicare-backend/internal/modules/appointments/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-widgets/dto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/response"
	"github.com/Adeyod/medicare-backend/pkg/validation"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type ClinicWidgetsController struct {
	service *ClinicWidgetsService
}

func NewClinicWidgetsController(
	service *ClinicWidgetsService,
) *ClinicWidgetsController {
	return &ClinicWidgetsController{
		service: service,
	}
}

func (controller *ClinicWidgetsController) CreateClinicWidget(
	c *gin.Context,
) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not authorized to access this resource."))
		c.Abort()
		return
	}

	var input dto.CreateClinicWidgetDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	widget, err := controller.service.Create(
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
		Message: "Clinic widget created successfully.",
		Data:    widget,
	})
}

func (controller *ClinicWidgetsController) FindClinicWidgetsByClinicID(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.BadRequest("You are not authorized to access this resource."))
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

	widgets, total, err := controller.service.FindByClinicID(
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
		Message: "Clinic widgets retrieved successfully.",
		Data: gin.H{
			"widgets": widgets,
			"page":    page,
			"limit":   limit,
			"total":   total,
		},
	})
}

func (controller *ClinicWidgetsController) FindClinicWidgetByID(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not authorized to access this resource."))
		c.Abort()
		return
	}

	widgetID, err := bson.ObjectIDFromHex(c.Param("widgetId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic widget ID"))
		c.Abort()
		return
	}

	widget, err := controller.service.FindByID(
		c.Request.Context(),
		clinicContext.ClinicID,
		widgetID,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic widget retrieved successfully.",
		Data:    widget,
	})
}

func (controller *ClinicWidgetsController) UpdateClinicWidget(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not authorized to access this resource."))
		c.Abort()
		return
	}

	widgetID, err := bson.ObjectIDFromHex(c.Param("widgetId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid widget ID."))
		c.Abort()
		return
	}

	var input dto.UpdateClinicWidgetDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	widget, err := controller.service.Update(
		c.Request.Context(),
		clinicContext.ClinicID,
		widgetID,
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
		Message: "Clinic widget updated successfully.",
		Data:    widget,
	})
}

func (controller *ClinicWidgetsController) UpdateClinicWidgetStatus(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not authorized to access this resource."))
		c.Abort()
		return
	}

	widgetID, err := bson.ObjectIDFromHex(c.Param("widgetId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid widget ID"))
		c.Abort()
		return
	}

	var input dto.UpdateClinicWidgetStatusDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	widget, err := controller.service.UpdateStatus(
		c.Request.Context(),
		clinicContext.ClinicID,
		widgetID,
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
		Message: "Clinic widget status updated successfully",
		Data:    widget,
	})
}

func (controller *ClinicWidgetsController) DeleteClinicWidget(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Unauthorized("You are not authorized to access this resource."))
		c.Abort()
		return
	}

	widgetID, err := bson.ObjectIDFromHex(c.Param("widgetId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic widget ID"))
		c.Abort()
		return
	}

	if err := controller.service.Delete(
		c.Request.Context(),
		clinicContext.ClinicID,
		widgetID,
	); err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic widget deleted successfully.",
	})
}

func (controller *ClinicWidgetsController) FindPublicClinicWidget(
	c *gin.Context,
) {
	publicID := c.Param("publicId")

	if publicID == "" {
		c.Error(apperrors.BadRequest("Widget public ID is required."))
		c.Abort()
		return
	}

	widget, err := controller.service.FindPublicConfigByPublicID(
		c.Request.Context(),
		publicID,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic widget retrieved successfully.",
		Data:    widget,
	})
}

func (controller *ClinicWidgetsController) FindPublicDoctors(c *gin.Context) {
	publicID := c.Param("publicId")

	if publicID == "" {
		c.Error(apperrors.BadRequest("Widget public ID is required."))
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

	searchParams := c.Query("searchParams")

	doctors, err := controller.service.FindPublicDoctors(
		c.Request.Context(),
		publicID,
		c.GetHeader("Origin"),
		page,
		limit,
		searchParams,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic doctors retrieved successfully.",
		Data:    doctors,
	})
}

func (controller *ClinicWidgetsController) ListPublicAvailableSlots(c *gin.Context) {

	publicId := c.Param("publicId")
	if publicId == "" {
		c.Error(apperrors.BadRequest("Public ID is required"))
		c.Abort()
		return
	}

	origin := c.GetHeader("Origin")
	// if origin == "" {
	// 	c.Error(apperrors.BadRequest("Origin is required."))
	// 	c.Abort()
	// 	return
	// }

	widget, err := controller.service.ResolvePublicWidget(
		c.Request.Context(), publicId, origin,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	var input appointmentsdto.ListAvailableSlotsDto
	if err := c.ShouldBindQuery(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	slots, err := controller.service.ListPublicAvailableSlots(
		c.Request.Context(), widget.ClinicID, input,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Available appointment slots retrieved successfully.",
		Data:    slots,
	})
}

func (controller *ClinicWidgetsController) CheckPublicAppointmentAvailability(c *gin.Context) {
	publicID := c.Param("publicId")
	if publicID == "" {
		c.Error(apperrors.BadRequest("Public ID is required."))
		c.Abort()
		return
	}

	origin := c.GetHeader("Origin")
	// if origin == "" {
	// 	c.Error(apperrors.BadRequest("Origin is required."))
	// 	c.Abort()
	// 	return
	// }

	widget, err := controller.service.ResolvePublicWidget(
		c.Request.Context(), publicID, origin,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	var input appointmentsdto.CheckAvailabilityDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}
	available, err := controller.service.CheckPublicAppointmentAvailability(
		c.Request.Context(), widget.ClinicID, input,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Appointment availability checked successfully.",
		Data:    available,
	})

}

func (controller *ClinicWidgetsController) CreatePublicAppointment(c *gin.Context) {
	publicID := c.Param("publicId")
	if publicID == "" {
		c.Error(apperrors.BadRequest("Public ID is required."))
		c.Abort()
		return
	}

	origin := c.GetHeader("Origin")

	widget, err := controller.service.ResolvePublicWidget(
		c.Request.Context(), publicID, origin,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	var input appointmentsdto.CreateAppointmentDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	if strings.TrimSpace(input.ClinicPatientID) != "" {
    c.Error(apperrors.BadRequest(
        "Public bookings must use guest patient details.",
    ))
    c.Abort()
    return
}

	appointment, err := controller.service.CreatePublicAppointment(
		c.Request.Context(), widget.ClinicID, nil, input,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.Response{
		Status:  http.StatusCreated,
		Success: true,
		Message: "Appointment booking request created successfully.",
		Data:    appointment,
	})
}

func (controller *ClinicWidgetsController) FindPublicServices(c *gin.Context) {
	publicID := c.Param("publicId")
	if publicID == "" {
		c.Error(apperrors.BadRequest("Invalid public ID"))
		c.Abort()
		return
	}

	page, err := strconv.Atoi(c.DefaultQuery("page", "i"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "i"))
	if err != nil || limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	origin := c.GetHeader("Origin")

	result, err := controller.service.FindPublicServices(
		c.Request.Context(),
		publicID,
		origin,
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
		Message: "Clinic services retrieved successfully.",
		Data:    result,
	})
}

func (controller *ClinicWidgetsController) FindPublicDoctorsByService(c *gin.Context) {
	publicID := c.Param("publicId")
	if publicID == "" {
		c.Error(apperrors.BadRequest("Widget public ID is required"))
		c.Abort()
		return
	}

	serviceID, err := bson.ObjectIDFromHex(c.Param("serviceId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic service ID"))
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

	doctors, err := controller.service.FindPublicDoctorsByService(
		c.Request.Context(),
		publicID,
		c.GetHeader("Origin"),
		serviceID,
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
		Message: "Doctors qualified for this clinic service retrieved successfully.",
		Data:    doctors,
	})
}

func (controller *ClinicWidgetsController) ListPublicServiceAvailableSlots(c *gin.Context) {
	publicID := c.Param("publicId")
	if publicID == "" {
		c.Error(apperrors.BadRequest("Widget public ID is required."))
		c.Abort()
		return
	}

	serviceID, err := bson.ObjectIDFromHex(c.Param("serviceId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic service ID"))
		c.Abort()
		return
	}

	var input appointmentsdto.ListAvailableSlotsDto
	if err := c.ShouldBindQuery(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	result, err := controller.service.ListPublicServiceAvailableSlots(
		c.Request.Context(),
		publicID,
		serviceID,
		c.GetHeader("Origin"),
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
		Message: "Available appointment slots retrieved successfully.",
		Data:    result,
	})
}
