package knowledgebase

import (
	"fmt"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Adeyod/medicare-backend/internal/modules/knowledge-base/embedding"
	"github.com/Adeyod/medicare-backend/internal/modules/knowledge-base/repository"
)

type KnowledgeBaseModule struct {
	Repository *repository.KnowledgeBaseRepository
	Embedder   embedding.Embedder
	Service    *KnowledgeBaseService
	Controller *KnowledgeBaseController
}

func NewModule(
	database *mongo.Database,
	embeddingConfig embedding.Config,
) (*KnowledgeBaseModule, error) {

	repo := repository.NewKnowledgeBaseRepository(database)

	embedder, err := embedding.NewEmbedder(embeddingConfig)
	if err != nil {
		return nil, fmt.Errorf("initialize embedding provider: %w", err)
	}

	service := NewKnowledgeBaseService(
		repo,
		embedder,
	)

	controller := NewKnowledgeBaseController(service)

	return &KnowledgeBaseModule{
		Repository: repo,
		Embedder:   embedder,
		Service:    service,
		Controller: controller,
	}, nil
}
