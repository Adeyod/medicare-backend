package patients

import (
	"net/http"

	"github.com/Adeyod/medicare-backend/internal/middleware"
	"github.com/Adeyod/medicare-backend/internal/modules/patients/dto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/response"
	"github.com/Adeyod/medicare-backend/pkg/validation"
	"github.com/gin-gonic/gin"
)

type PatientsController struct {
	patientsService *PatientsService
}

func NewPatientsController(
	patientsService *PatientsService,
) *PatientsController {
	return &PatientsController{
		patientsService: patientsService,
	}
}

func (controller *PatientsController) CreateMyProfile(
	c *gin.Context,
) {
	currentUser := middleware.GetCurrentUser(c)

	if currentUser == nil {
		c.Error(apperrors.Unauthorized(
			"Authentication is required.",
		))
		c.Abort()
		return
	}

	var input dto.CreatePatientProfileDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	profile, err := controller.patientsService.CreateMyProfile(
		c.Request.Context(), currentUser.Sub, input,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.Response{
		Status:  http.StatusCreated,
		Success: true,
		Message: "Patient profile created successfully.",
		Data:    profile,
	})
}

func (controller *PatientsController) FindMyProfile(
	c *gin.Context,
) {
	currentUser := middleware.GetCurrentUser(c)
	if currentUser == nil {
		c.Error(apperrors.Unauthorized("Authentication is required."))
		c.Abort()
		return
	}

	profile, err := controller.patientsService.FindMyProfile(
		c.Request.Context(), currentUser.Sub,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Patient profile retrieved successfully.",
		Data:    profile,
	})
}

func (controller *PatientsController) UpdateMyProfile(
	c *gin.Context,
) {
	currentUser := middleware.GetCurrentUser(c)

	if currentUser == nil {
		c.Error(apperrors.Unauthorized("Authentication is required."))
		c.Abort()
		return
	}

	var input dto.UpdatePatientProfileDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	profile, err := controller.patientsService.UpdateMyProfile(
		c.Request.Context(), currentUser.Sub, input,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Patient profile updated successfully.",
		Data:    profile,
	})
}
