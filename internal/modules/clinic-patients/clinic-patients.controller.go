package clinicpatients

import (
	"net/http"

	"github.com/Adeyod/medicare-backend/internal/middleware"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-patients/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-patients/schema"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/response"
	"github.com/Adeyod/medicare-backend/pkg/validation"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type ClinicPatientsController struct {
	service *ClinicPatientsService
}

func NewClinicPatientsController(
	service *ClinicPatientsService,
) *ClinicPatientsController {
	return &ClinicPatientsController{
		service: service,
	}
}

func (controller *ClinicPatientsController) AddRegisteredPatient(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)

	var input dto.AddClinicPatientDto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	userID, err := bson.ObjectIDFromHex(input.UserID)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	patient, err := controller.service.AddRegisteredPatient(
		c.Request.Context(), clinicContext.ClinicID, userID, clinicContext.UserID,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.Response{
		Status:  http.StatusCreated,
		Success: true,
		Message: "Patient successfully added to clinic.",
		Data:    patient,
	})
}

func (controller *ClinicPatientsController) CreateGuestPatient(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)

	var input dto.CreateGuestClinicPatientDto
	if err := c.ShouldBindBodyWithJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	addedBy := clinicContext.UserID

	patient, err := controller.service.CreateGuestPatient(
		c.Request.Context(),
		clinicContext.ClinicID,
		input,
		schema.ClinicPatientSourceClinicAdmin,
		&addedBy,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.Response{
		Status:  http.StatusCreated,
		Success: true,
		Message: "Guest patient added to clinic successfully.",
		Data:    patient,
	})
}

func (controller *ClinicPatientsController) FindByID(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)

	clinicPatientID, err := bson.ObjectIDFromHex(c.Param("clinicPatientId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic patient association ID."))
		c.Abort()
		return
	}

	patient, err := controller.service.FindByID(
		c.Request.Context(), clinicContext.ClinicID, clinicPatientID,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic patient retrieved successfully.",
		Data:    patient,
	})
}

func (controller *ClinicPatientsController) FindByClinicID(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)

	var query dto.ListClinicPatientsDto
	if err := c.ShouldBindQuery(&query); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	page := query.Page
	limit := query.Limit
	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	patients, total, err := controller.service.FindByClinicID(
		c.Request.Context(), clinicContext.ClinicID, page, limit,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic patients retrieved successfully.",
		Data: gin.H{
			"patients": patients,
			"total":    total,
			"page":     page,
			"limit":    limit,
		},
	})
}

func (controller *ClinicPatientsController) RemovePatient(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)

	clinicPatientID, err := bson.ObjectIDFromHex(c.Param("clinicPatientId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic patient ID."))
		c.Abort()
		return
	}

	patient, err := controller.service.RemovePatient(
		c.Request.Context(),
		clinicContext.ClinicID,
		clinicPatientID,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Patient successfully removed from clinic.",
		Data:    patient,
	})
}
