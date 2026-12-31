package doctors

import (
	"net/http"

	"github.com/Adeyod/medicare-backend/internal/middleware"
	"github.com/Adeyod/medicare-backend/internal/modules/doctors/dto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/response"
	"github.com/Adeyod/medicare-backend/pkg/validation"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type DoctorsController struct {
	service *DoctorsService
}

func NewDoctorsController(
	doctorsService *DoctorsService,
) *DoctorsController {
	return &DoctorsController{
		service: doctorsService,
	}
}

func (controller *DoctorsController) CreateDoctorProfile(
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

	var input dto.CreateDoctorProfileDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	profile, err := controller.service.CreateProfile(
		c.Request.Context(),
		currentUser.Sub,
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
		Message: "Doctor profile created successfully",
		Data:    profile,
	})
}

func (controller *DoctorsController) FindMyDoctorProfile(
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

	profile, err := controller.service.FindMyProfile(c.Request.Context(), currentUser.Sub)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Doctor profile retrieved successfully.",
		Data:    profile,
	})
}

func (controller *DoctorsController) FindDoctorProfileByID(
	c *gin.Context,
) {
	profileID, err := bson.ObjectIDFromHex(c.Param("doctorId"))

	if err != nil {
		c.Error(apperrors.BadRequest("Invalid doctor profile ID"))
		c.Abort()
		return
	}

	profile, err := controller.service.FindProfileByID(
		c.Request.Context(),
		profileID,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Doctor profile retrieved successfully.",
		Data:    profile,
	})
}

func (controller *DoctorsController) UpdateMyDoctorProfile(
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

	var input dto.UpdateDoctorProfileDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	profile, err := controller.service.UpdateMyProfile(
		c.Request.Context(),
		currentUser.Sub,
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
		Message: "Doctor profile updated successfully.",
		Data:    profile,
	})
}

func (controller *DoctorsController) RemoveMySpecialization(
	c *gin.Context,
) {
	currentUser := middleware.GetCurrentUser(c)

	if currentUser == nil {
		c.Error(apperrors.Unauthorized(
			"Authentication is required",
		))
		c.Abort()
		return
	}

	specialization := c.Param("specialization")

	profile, err := controller.service.RemoveSpecialization(
		c.Request.Context(), currentUser.Sub, specialization,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Specialization removed successfully.",
		Data:    profile,
	})
}
