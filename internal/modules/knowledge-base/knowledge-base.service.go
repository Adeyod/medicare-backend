package knowledgebase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Adeyod/medicare-backend/internal/modules/knowledge-base/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/knowledge-base/embedding"
	"github.com/Adeyod/medicare-backend/internal/modules/knowledge-base/repository"
	"github.com/Adeyod/medicare-backend/internal/modules/knowledge-base/schema"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
)

const (
	ChunkSize    = 1000
	ChunkOverlap = 150
)

type KnowledgeBaseService struct {
	Repository *repository.KnowledgeBaseRepository
	Embedder   embedding.Embedder
}

func NewKnowledgeBaseService(
	repository *repository.KnowledgeBaseRepository,
	embedder embedding.Embedder,
) *KnowledgeBaseService {
	return &KnowledgeBaseService{
		Repository: repository,
		Embedder:   embedder,
	}
}

func (service *KnowledgeBaseService) CreateSource(
	ctx context.Context,
	clinicID bson.ObjectID,
	input dto.CreateKnowledgeSourceDto,
) (*schema.KnowledgeSource, error) {

	input.Title = strings.TrimSpace(input.Title)
	input.Content = strings.TrimSpace(input.Content)
	input.Description = strings.TrimSpace(input.Description)
	input.Category = strings.TrimSpace(input.Category)

	if clinicID.IsZero() {
		return nil, apperrors.BadRequest("invalid clinic ID")
	}

	if input.Title == "" || len([]rune(input.Content)) < 20 {
		return nil, apperrors.BadRequest("title and sufficient content are required")
	}

	source := &schema.KnowledgeSource{
		ID:          bson.NewObjectID(),
		ClinicID:    clinicID,
		Title:       input.Title,
		Description: input.Description,
		Category:    input.Category,
		Content:     input.Content,
		Status:      schema.KnowledgeSourceProcessing,
		CreatedAt:   now(),
		UpdatedAt:   now(),
	}

	if err := service.Repository.CreateSource(ctx, source); err != nil {
		return nil, fmt.Errorf("create knowledge source: %w", err)
	}

	// The original source is persisted before embedding.
	// This allows failed processing to be retried later.
	if err := service.processSource(ctx, source); err != nil {
		_ = service.Repository.UpdateSourceStatus(
			ctx,
			source.ID,
			clinicID,
			schema.KnowledgeSourceFailed,
			0,
			err.Error(),
		)

		return nil, fmt.Errorf("process knowledge source: %w", err)
	}

	return service.Repository.FindSource(ctx, source.ID, clinicID)
}

func (service *KnowledgeBaseService) UpdateSource(
	ctx context.Context,
	clinicID bson.ObjectID,
	sourceID bson.ObjectID,
	input dto.UpdateKnowledgeSourceDto,
) (*schema.KnowledgeSource, error) {
	if clinicID.IsZero() || sourceID.IsZero() {
		return nil, apperrors.BadRequest("invalid clinic or source ID")
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.Category = strings.TrimSpace(input.Category)
	input.Content = strings.TrimSpace(input.Content)

	if input.Title == "" || len([]rune(input.Content)) < 20 {
		return nil, apperrors.BadRequest("title and sufficient content are required")
	}

	source, err := service.Repository.FindSource(ctx, sourceID, clinicID)
	if err != nil {
		return nil, fmt.Errorf("find knowledge source: %w", err)
	}

	if source == nil {
		return nil, apperrors.NotFound("Knowledge source not found.")
	}

	if err := service.Repository.UpdateSource(
		ctx,
		sourceID,
		clinicID,
		input.Title,
		input.Description,
		input.Category,
		input.Content,
	); err != nil {
		return nil, fmt.Errorf("update knowledge source: %w", err)
	}

	if err := service.Repository.DeleteChunksBySource(
		ctx, sourceID, clinicID,
	); err != nil {
		_ = service.Repository.UpdateSourceStatus(
			ctx, sourceID, clinicID, schema.KnowledgeSourceFailed, 0, err.Error(),
		)

		return nil, fmt.Errorf("delete previous knowledge chunks: %w", err)
	}

	updatedSource := &schema.KnowledgeSource{
		ID:          sourceID,
		ClinicID:    clinicID,
		Title:       input.Title,
		Description: input.Description,
		Category:    input.Category,
		Content:     input.Content,
	}

	if err := service.processSource(ctx, updatedSource); err != nil {
		_ = service.Repository.DeleteChunksBySource(
			ctx, sourceID, clinicID,
		)

		_ = service.Repository.UpdateSourceStatus(
			ctx, sourceID, clinicID, schema.KnowledgeSourceFailed, 0, err.Error(),
		)

		return nil, fmt.Errorf("reprocess knowledge source: %w", err)
	}

	return service.Repository.FindSource(ctx, sourceID, clinicID)
}

func (service *KnowledgeBaseService) processSource(
	ctx context.Context,
	source *schema.KnowledgeSource,
) error {

	textChunks := splitIntoChunks(source.Content)

	if len(textChunks) == 0 {
		return errors.New("knowledge source produced no chunks")
	}

	embeddings, err := service.Embedder.Embed(ctx, textChunks)
	if err != nil {
		return fmt.Errorf("generate embeddings: %w", err)
	}

	if len(embeddings) != len(textChunks) {
		return errors.New("embedding count mismatch")
	}

	chunks := make([]schema.KnowledgeChunk, 0, len(textChunks))

	for i, content := range textChunks {
		if len(embeddings[i]) == 0 {
			return fmt.Errorf("empty embedding for chunk %d", i)
		}

		chunks = append(chunks, schema.KnowledgeChunk{
			ID:             bson.NewObjectID(),
			ClinicID:       source.ClinicID,
			SourceID:       source.ID,
			Title:          source.Title,
			Category:       source.Category,
			Content:        content,
			ChunkIndex:     i,
			Embedding:      embeddings[i],
			EmbeddingModel: service.Embedder.Model(),
			CreatedAt:      now(),
		})
	}

	if err := service.Repository.InsertChunks(ctx, chunks); err != nil {
		return fmt.Errorf("save knowledge chunks: %w", err)
	}

	if err := service.Repository.UpdateSourceStatus(
		ctx,
		source.ID,
		source.ClinicID,
		schema.KnowledgeSourceReady,
		len(chunks),
		"",
	); err != nil {
		return fmt.Errorf("update knowledge source status: %w", err)
	}

	return nil
}

func splitIntoChunks(content string) []string {
	content = strings.TrimSpace(content)

	runes := []rune(content)

	if len(runes) == 0 {
		return nil
	}

	var chunks []string

	start := 0

	for start < len(runes) {
		end := start + ChunkSize

		if end >= len(runes) {
			end = len(runes)
		} else {
			// Prefer ending at a word boundary.
			for end > start && !unicode.IsSpace(runes[end]) {
				end--
			}

			if end <= start {
				end = start + ChunkSize
			}
		}

		chunk := strings.TrimSpace(string(runes[start:end]))

		if chunk != "" {
			chunks = append(chunks, chunk)
		}

		if end >= len(runes) {
			break
		}

		next := end - ChunkOverlap

		if next <= start {
			next = end
		}

		start = next
	}

	return chunks
}

func (service *KnowledgeBaseService) FindSource(
	ctx context.Context,
	clinicID bson.ObjectID,
	sourceID bson.ObjectID,
) (*schema.KnowledgeSource, error) {
	if clinicID.IsZero() || sourceID.IsZero() {
		return nil, apperrors.BadRequest("Invalid clinic or source ID.")
	}

	source, err := service.Repository.FindSource(ctx, sourceID, clinicID)
	if err != nil {
		return nil, err
	}

	if source == nil {
		return nil, apperrors.NotFound("Knowledge source not found")
	}

	return source, nil
}

func (service *KnowledgeBaseService) ListSources(
	ctx context.Context,
	clinicID bson.ObjectID,
	page int64,
	limit int64,
) ([]schema.KnowledgeSource, int64, error) {

	if clinicID.IsZero() {
		return nil, 0, apperrors.BadRequest("Invalid clinic ID")
	}

	if page < 1 {
		page = 1
	}

	if limit < 1 || limit > 100 {
		limit = 20
	}

	skip := (page - 1) * limit

	return service.Repository.ListSources(ctx, clinicID, skip, limit)
}

func (service *KnowledgeBaseService) DeleteSource(
	ctx context.Context,
	clinicID bson.ObjectID,
	sourceID bson.ObjectID,
) error {
	if clinicID.IsZero() || sourceID.IsZero() {
		return apperrors.BadRequest("Invalid clinic or source ID")
	}

	source, err := service.Repository.FindSource(ctx, sourceID, clinicID)
	if err != nil {
		return err
	}

	if source == nil {
		return apperrors.NotFound("Knowledge source not found")
	}

	if err := service.Repository.DeleteChunksBySource(
		ctx,
		sourceID,
		clinicID,
	); err != nil {
		return fmt.Errorf("delete knowledge chunks: %w", err)
	}

	if err := service.Repository.DeleteSource(
		ctx,
		sourceID,
		clinicID,
	); err != nil {
		return fmt.Errorf("delete knowledge source: %w", err)
	}

	return nil
}

// SearchKnowledge retrieves clinic-specific knowledge using vector similarity.
// This method will be consumed by ClinicConversationsService.
func (service *KnowledgeBaseService) SearchKnowledge(
	ctx context.Context,
	clinicID bson.ObjectID,
	query string,
	limit int,
) ([]schema.RetrievedKnowledgeChunk, error) {

	query = strings.TrimSpace(query)

	if query == "" {
		return nil, apperrors.BadRequest("search query is required")
	}

	if clinicID.IsZero() {
		return nil, apperrors.BadRequest("invalid clinic ID")
	}

	if limit < 1 || limit > 20 {
		limit = 5
	}

	vectors, err := service.Embedder.Embed(ctx, []string{query})
	if err != nil {
		return nil, fmt.Errorf("embed search query: %w", err)
	}

	if len(vectors) != 1 || len(vectors[0]) == 0 {
		return nil, errors.New("invalid query embedding response")
	}

	return service.Repository.SearchSimilarChunks(
		ctx,
		clinicID,
		vectors[0],
		limit,
	)
}

func now() time.Time {
	return time.Now().UTC()
}
