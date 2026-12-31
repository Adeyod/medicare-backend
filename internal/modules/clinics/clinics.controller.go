package clinics

import (
	"net/http"

	"github.com/Adeyod/medicare-backend/internal/middleware"
	"github.com/Adeyod/medicare-backend/internal/modules/clinics/dto"
	commonDto "github.com/Adeyod/medicare-backend/pkg/common/dto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/response"
	"github.com/Adeyod/medicare-backend/pkg/validation"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type ClinicsController struct {
	service *ClinicsService
}

func NewClinicsController(
	clinicsService *ClinicsService,
) *ClinicsController {
	return &ClinicsController{
		service: clinicsService,
	}
}

// CreateClinic godoc
// @Summary Create a clinic
// @Description Creates a new clinic for the authenticated user.
// @Tags Clinics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body dto.CreateClinicDto true "Clinic details"
// @Success 201 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /clinics/create-clinic [post]
func (controller *ClinicsController) CreateClinic(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	if user == nil {
		c.Error(apperrors.Unauthorized("Authentication is required."))
		c.Abort()
		return
	}

	var input dto.CreateClinicDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	clinic, err := controller.service.Create(
		c.Request.Context(), user.Sub, input,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.Response{
		Status:  http.StatusCreated,
		Success: true,
		Message: "Clinic created successfully",
		Data:    clinic,
	})
}

// FindMyClinics godoc
// @Summary Get my clinics
// @Description Retrieves all non-deleted clinics owned by the authenticated user.
// @Tags Clinics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /clinics/get-my-clinics [get]
func (controller *ClinicsController) FindMyClinics(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	if user == nil {
		c.Error(apperrors.Unauthorized("Authentication is required."))
		c.Abort()
		return
	}

	query := commonDto.QueryWithPaginationDto{
		Page:  1,
		Limit: 10,
	}

	if err := c.ShouldBindQuery(&query); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	clinics, err := controller.service.FindMyClinics(
		c.Request.Context(), user.Sub, query.Page, query.Limit, query.SearchParams,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinics retrieved successfully.",
		Data:    clinics,
	})
}

// FindClinic godoc
// @Summary Get a clinic
// @Description Retrieves a clinic belonging to the authenticated user.
// @Tags Clinics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param clinicId path string true "Clinic ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /clinics/get-clinic-by-id/{clinicId} [get]
func (controller *ClinicsController) FindByID(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	if user == nil {
		c.Error(apperrors.Unauthorized("Authentication is required."))
		c.Abort()
		return
	}

	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))

	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic ID."))
		c.Abort()
		return
	}

	clinic, err := controller.service.FindByID(
		c.Request.Context(),
		clinicID,
		user.Sub,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic retrieved sucessfully.",
		Data:    clinic,
	})
}

// UpdateClinic godoc
// @Summary Update a clinic
// @Description Updates a clinic belonging to the authenticated user.
// @Tags Clinics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param clinicId path string true "Clinic ID"
// @Param input body dto.UpdateClinicDto true "Clinic update details"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /clinics/update-clinic/{clinicId} [patch]
func (controller *ClinicsController) UpdateClinic(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	if user == nil {
		c.Error(apperrors.Unauthorized("Authentication is required"))
		c.Abort()
		return
	}

	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))

	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic ID"))
		c.Abort()
		return
	}

	var input dto.UpdateClinicDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	clinic, err := controller.service.Update(
		c.Request.Context(), clinicID, user.Sub, input,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic updated successfully.",
		Data:    clinic,
	})
}

// DeleteClinic godoc
// @Summary Delete a clinic
// @Description Soft deletes a clinic belonging to the authenticated user.
// @Tags Clinics
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param clinicId path string true "Clinic ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /clinics/delete-clinic/{clinicId} [delete]
func (controller *ClinicsController) DeleteClinic(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	if user == nil {
		c.Error(apperrors.Unauthorized("Authentication is required."))
		c.Abort()
		return
	}

	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))

	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic ID."))
		c.Abort()
		return
	}

	if err := controller.service.Delete(
		c.Request.Context(),
		clinicID,
		user.Sub,
	); err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic deleted successfully.",
	})
}
