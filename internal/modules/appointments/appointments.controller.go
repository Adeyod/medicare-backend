package appointments

import (
	"net/http"

	"github.com/Adeyod/medicare-backend/internal/modules/appointments/dto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/response"
	"github.com/Adeyod/medicare-backend/pkg/validation"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type AppointmentController struct {
	service *AppointmentService
}

func NewAppointmentController(
	service *AppointmentService,
) *AppointmentController {
	return &AppointmentController{
		service: service,
	}
}

func parseAppointmentIDs(c *gin.Context) (bson.ObjectID, bson.ObjectID, error) {
	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))
	if err != nil {
		return bson.NilObjectID, bson.NilObjectID, err
	}

	appointmentID, err := bson.ObjectIDFromHex(c.Param("appointmentId"))
	if err != nil {
		return bson.NilObjectID, bson.NilObjectID, err
	}

	return clinicID, appointmentID, nil
}

func (controller *AppointmentController) CreateAppointment(c *gin.Context) {
	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic ID"))
		c.Abort()
		return
	}

	var input dto.CreateAppointmentDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	appointment, err := controller.service.CreateAppointment(
		c.Request.Context(), clinicID, nil, input,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.Response{
		Status:  http.StatusCreated,
		Success: true,
		Message: "Appointment created successfully.",
		Data:    appointment,
	})
}

func (controller *AppointmentController) CheckAvailability(c *gin.Context) {
	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic ID"))
		c.Abort()
		return
	}

	var input dto.CheckAvailabilityDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	available, err := controller.service.CheckAvailability(
		c.Request.Context(), clinicID, input,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Availability checked successfully.",
		Data:    available,
	})
}

func (controller *AppointmentController) FindAppointmentByID(c *gin.Context) {
	clinicID, appointmentID, err := parseAppointmentIDs(c)
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic or appointment ID."))
		c.Abort()
		return
	}

	appointment, err := controller.service.FindByID(
		c.Request.Context(), clinicID, appointmentID,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Appointment retrieved successfully.",
		Data:    appointment,
	})
}

func (controller *AppointmentController) FindAppointmentsByClinicID(c *gin.Context) {
	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic ID"))
		c.Abort()
		return
	}

	var input dto.ListAppointmentsDto

	if err := c.ShouldBindQuery(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	appointments, total, err := controller.service.FindByClinicID(
		c.Request.Context(),
		clinicID, input,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	data := bson.M{
		"appointments": appointments,
		"totalCounts":  total,
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Appointments retrieved successfully.",
		Data:    data,
	})
}

func (controller *AppointmentController) RescheduleAppointment(c *gin.Context) {
	clinicID, appointmentID, err := parseAppointmentIDs(c)
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic or appointment ID"))
		c.Abort()
		return
	}

	var input dto.RescheduleAppointmentDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	appointment, err := controller.service.Reschedule(
		c.Request.Context(), clinicID, appointmentID, input,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Appointment rescheduled successfully.",
		Data:    appointment,
	})
}

func (controller *AppointmentController) AssignDoctorToAppointment(c *gin.Context) {
	clinicID, appointmentID, err := parseAppointmentIDs(c)
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic and appointment ID"))
		c.Abort()
		return
	}

	var input dto.AssignDoctorDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	appointment, err := controller.service.AssignDoctor(
		c.Request.Context(), clinicID, appointmentID, input,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Doctor assigned successfully.",
		Data:    appointment,
	})
}

func (controller *AppointmentController) UpdateAppointmentStatus(c *gin.Context) {
	clinicID, appointmentID, err := parseAppointmentIDs(c)
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic or appointment ID"))
		c.Abort()
		return
	}

	var input dto.UpdateAppointmentStatusDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	appointment, err := controller.service.UpdateStatus(
		c.Request.Context(),
		clinicID, appointmentID, input.Status, nil, input.Reason,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Appointment status updated successfully.",
		Data:    appointment,
	})
}

func (controller *AppointmentController) ListAvailableSlots(c *gin.Context) {
	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic ID."))
		c.Abort()
		return
	}

	var input dto.ListAvailableSlotsDto

	if err := c.ShouldBindQuery(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	result, err := controller.service.ListAvailableSlots(
		c.Request.Context(),
		clinicID, input,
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
