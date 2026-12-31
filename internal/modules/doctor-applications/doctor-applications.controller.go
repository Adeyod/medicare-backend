package doctorapplications

import (
	"fmt"
	"net/http"

	"github.com/Adeyod/medicare-backend/internal/middleware"
	"github.com/Adeyod/medicare-backend/internal/modules/doctor-applications/dto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/response"
	"github.com/Adeyod/medicare-backend/pkg/validation"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type DoctorApplicationsController struct {
	service *DoctorApplicationsService
}

func NewDoctorApplicationsController(
	service *DoctorApplicationsService,
) *DoctorApplicationsController {
	return &DoctorApplicationsController{
		service: service,
	}
}

func (controller *DoctorApplicationsController) CreateApplication(
	c *gin.Context,
) {
	currentUser := middleware.GetCurrentUser(c)

	if currentUser == nil {
		c.Error(apperrors.Unauthorized("Authentication is required"))
		c.Abort()
		return
	}

	var input dto.CreateDoctorApplicationDto

	if err := c.ShouldBindJSON(&input); err != nil {
		fmt.Printf("I am trying 1234.....")
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	fmt.Printf("I am trying.....")

	application, err := controller.service.CreateApplication(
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
		Message: "Doctor application submitted successfully.",
		Data:    application,
	})
}

func (controller *DoctorApplicationsController) FindMyApplication(
	c *gin.Context,
) {
	currentUser := middleware.GetCurrentUser(c)

	if currentUser == nil {
		c.Error(apperrors.Unauthorized("Authentication required."))
		c.Abort()
		return
	}

	application, err := controller.service.FindMyApplication(
		c.Request.Context(),
		currentUser.Sub,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Doctor application retrieved successfully.",
		Data:    application,
	})

}

func (controller *DoctorApplicationsController) FindAllApplications(c *gin.Context) {
	var query dto.DoctorApplicationQueryDto

	if err := c.ShouldBindQuery(&query); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	applications, err := controller.service.FindAllApplications(
		c.Request.Context(), query,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Doctor applications retrieved successfully.",
		Data:    applications,
	})
}

func (controller *DoctorApplicationsController) FindApplicationByID(
	c *gin.Context,
) {
	applicationID, err := bson.ObjectIDFromHex(c.Param("applicationId"))

	if err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	application, err := controller.service.FindApplicationByID(
		c.Request.Context(),
		applicationID,
	)

	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Doctor application retrieved succesfully.",
		Data:    application,
	})
}

func (controller *DoctorApplicationsController) ReviewApplication(
	c *gin.Context,
) {
	currentUser := middleware.GetCurrentUser(c)

	if currentUser == nil {
		c.Error(apperrors.Unauthorized("Authentication is required."))
		c.Abort()
		return
	}

	applicationID, err := bson.ObjectIDFromHex(c.Param("applicationId"))

	if err != nil {
		c.Error(apperrors.BadRequest("Invalid doctor application ID"))
		c.Abort()
		return
	}

	var input dto.ReviewDoctorApplicationDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	application, err := controller.service.ReviewApplication(
		c.Request.Context(),
		applicationID,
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
		Message: "Doctor application reviewed successfully.",
		Data:    application,
	})
}
