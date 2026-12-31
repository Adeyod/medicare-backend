package knowledgebase

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Adeyod/medicare-backend/internal/modules/knowledge-base/dto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/response"
	"github.com/Adeyod/medicare-backend/pkg/validation"
)

type KnowledgeBaseController struct {
	Service *KnowledgeBaseService
}

func NewKnowledgeBaseController(
	service *KnowledgeBaseService,
) *KnowledgeBaseController {
	return &KnowledgeBaseController{
		Service: service,
	}
}

func (controller *KnowledgeBaseController) CreateSource(c *gin.Context) {
	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic ID"))
		c.Abort()
		return
	}

	var input dto.CreateKnowledgeSourceDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	source, err := controller.Service.CreateSource(
		c.Request.Context(),
		clinicID,
		input,
	)

	if err != nil {
		c.Error(apperrors.BadRequest("Failed to create knowledge source."))
		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.Response{
		Status:  http.StatusCreated,
		Success: true,
		Message: "Knowledge source created successfully",
		Data:    source,
	})
}

func (controller *KnowledgeBaseController) UpdateSource(c *gin.Context) {
	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic ID"))
		c.Abort()
		return
	}

	sourceID, err := bson.ObjectIDFromHex(c.Param("sourceId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid source ID"))
		c.Abort()
		return
	}

	var input dto.UpdateKnowledgeSourceDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	source, err := controller.Service.UpdateSource(
		c.Request.Context(), clinicID, sourceID, input,
	)

	if err != nil {
		status := apperrors.Internal("Internal server error")
		if err.Error() == "knowledge source not found" {
			status = apperrors.NotFound(err.Error())
		}

		if err.Error() == "invalid clinic or source ID" || err.Error() == "title and sufficient content are required" {
			status = apperrors.BadRequest(err.Error())
		}
		c.Error(status)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Knowledge source updated and reprocessed successfully.",
		Data:    source,
	})
}

func (controller *KnowledgeBaseController) ListSources(c *gin.Context) {
	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic ID"))
		c.Abort()
		return
	}

	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 64)

	sources, total, err := controller.Service.ListSources(
		c.Request.Context(),
		clinicID,
		page,
		limit,
	)

	if err != nil {
		c.Error(apperrors.BadRequest("Failed to retrieve knowledge sources."))
		c.Abort()
		return
	}

	res := gin.H{
		"data": sources,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Data:    res,
	})
}

func (controller *KnowledgeBaseController) FindSource(c *gin.Context) {
	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic ID"))
		c.Abort()
		return
	}

	sourceID, err := bson.ObjectIDFromHex(c.Param("sourceId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid source ID"))
		c.Abort()
		return
	}

	source, err := controller.Service.FindSource(
		c.Request.Context(),
		clinicID,
		sourceID,
	)

	if err != nil {
		c.Error(apperrors.NotFound(err.Error()))
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Sources retrieved successfully.",
		Data:    source,
	})
}

func (controller *KnowledgeBaseController) DeleteSource(c *gin.Context) {
	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic ID"))
		c.Abort()
		return
	}

	sourceID, err := bson.ObjectIDFromHex(c.Param("sourceId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid source ID"))
		c.Abort()
		return
	}

	err = controller.Service.DeleteSource(
		c.Request.Context(),
		clinicID,
		sourceID,
	)

	if err != nil {
		c.Error(apperrors.Internal(err.Error()))
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Knowledge source deleted successfully",
	})
}

func (controller *KnowledgeBaseController) SearchKnowledge(c *gin.Context) {
	clinicID, err := bson.ObjectIDFromHex(c.Param("clinicId"))
	if err != nil {
		c.Error(apperrors.BadRequest("Invalid clinic ID"))
		c.Abort()
		return
	}

	var input dto.KnowledgeSearchDto

	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(apperrors.BadRequest(validation.FormatValidationError(err)))
		c.Abort()
		return
	}

	results, err := controller.Service.SearchKnowledge(
		c.Request.Context(),
		clinicID,
		input.Query,
		input.Limit,
	)

	if err != nil {
		c.Error(apperrors.Internal(err.Error()))
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Status:  http.StatusOK,
		Success: true,
		Message: "Source retrieved successfully.",
		Data:    results,
	})
}
