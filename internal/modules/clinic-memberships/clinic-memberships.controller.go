package clinicmemberships

import (
	"net/http"

	"github.com/Adeyod/medicare-backend/internal/middleware"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships/dto"
	commondto "github.com/Adeyod/medicare-backend/pkg/common/dto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/response"
	"github.com/Adeyod/medicare-backend/pkg/validation"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type ClinicMembershipsController struct {
	service *ClinicMembershipService
}

func NewClinicMembershipsController(
	service *ClinicMembershipService,
) *ClinicMembershipsController {
	return &ClinicMembershipsController{
		service: service,
	}
}

func (controller *ClinicMembershipsController) AddMember(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Forbidden("Clinic context is required."))
		c.Abort()
		return
	}

	var input dto.CreateClinicMembershipDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	membership, err := controller.service.Create(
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
		Message: "Clinic membership created successfully.",
		Data:    membership,
	})
}

func (controller *ClinicMembershipsController) FindMembers(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Forbidden("Clinic context is required."))
		c.Abort()
		return
	}

	query := commondto.QueryWithPaginationDto{
		Page:  1,
		Limit: 10,
	}

	if err := c.ShouldBindQuery(&query); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	result, err := controller.service.FindByClinicID(
		c.Request.Context(),
		clinicContext.ClinicID, query,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic members retrieved successfully.",
		Data:    result,
	})
}

func (controller *ClinicMembershipsController) RevokeMembership(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Forbidden("Clinic context is required."))
		c.Abort()
		return
	}

	membershipID, err := bson.ObjectIDFromHex(c.Param("membershipId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid membership ID."))
		c.Abort()
		return
	}

	if err := controller.service.Revoke(
		c.Request.Context(),
		clinicContext.ClinicID,
		membershipID,
	); err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic membership revoked successfully.",
	})
}

func (controller *ClinicMembershipsController) ActivateMembership(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Forbidden("Clinic context is required."))
		c.Abort()
		return
	}

	membershipID, err := bson.ObjectIDFromHex(c.Param("membershipId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid membership ID."))
		c.Abort()
		return
	}

	membership, err := controller.service.Activate(
		c.Request.Context(),
		clinicContext.ClinicID,
		membershipID,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic membership activated successfully.",
		Data:    membership,
	})
}

func (controller *ClinicMembershipsController) FindClinicDoctors(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)

	if clinicContext == nil {
		c.Error(apperrors.Forbidden("Clinic context is required."))
		c.Abort()
		return
	}

	query := commondto.QueryWithPaginationDto{
		Page:  1,
		Limit: 10,
	}

	if err := c.ShouldBindQuery(&query); err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	result, err := controller.service.FindActiveDoctorsByClinicID(
		c.Request.Context(),
		clinicContext.ClinicID, query,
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
		Data:    result,
	})

}

func (controller *ClinicMembershipsController) FindAccessibleClinics(c *gin.Context) {
	currentUser := middleware.GetCurrentUser(c)

	result, err := controller.service.FindAccessibleClinics(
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
		Message: "Accessible clinics retrieved successfully",
		Data:    result,
	})
}

func (controller *ClinicMembershipsController) SearchUsers(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)

	if clinicContext == nil {
		c.Error(apperrors.Forbidden("Clinic context is required"))
		c.Abort()
		return
	}

	query := commondto.QueryWithPaginationDto{
		Page:  1,
		Limit: 10,
	}

	if err := c.ShouldBindQuery(&query); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	search := c.Query("search")

	result, err := controller.service.SearchUsers(
		c.Request.Context(),
		clinicContext.ClinicID,
		search, int64(query.Page), int64(query.Limit),
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Available users retrieved successfully.",
		Data:    result,
	})
}

func (controller *ClinicMembershipsController) FindClinicDoctorByID(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Forbidden("Clinic context is required"))
		c.Abort()
		return
	}

	doctorProfileID, err := bson.ObjectIDFromHex(c.Param("doctorId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid doctor profile ID"))
		c.Abort()
		return
	}

	result, err := controller.service.FindClinicDoctorByID(
		c.Request.Context(), clinicContext.ClinicID, doctorProfileID,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic doctor retrieved successfully.",
		Data:    result,
	})
}

func (controller *ClinicMembershipsController) FindMemberByID(c *gin.Context) {
	clinicContext := middleware.GetClinicContext(c)
	if clinicContext == nil {
		c.Error(apperrors.Forbidden("Clinic context is required"))
		c.Abort()
		return
	}

	membershipID, err := bson.ObjectIDFromHex(c.Param("membershipId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid membership ID"))
		c.Abort()
		return
	}

	result, err := controller.service.FindMemberByID(
		c.Request.Context(), clinicContext.ClinicID, membershipID,
	)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Clinic member retrieved successfully.",
		Data:    result,
	})
}
