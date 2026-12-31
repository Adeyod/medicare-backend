package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type KnowledgeChunk struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"id"`
	ClinicID       bson.ObjectID `bson:"clinicId" json:"clinicId"`
	SourceID       bson.ObjectID `bson:"sourceId" json:"sourceId"`
	Title          string        `bson:"title" json:"title"`
	Category       string        `bson:"category" json:"category"`
	Content        string        `bson:"content" json:"content"`
	ChunkIndex     int           `bson:"chunkIndex" json:"chunkIndex"`
	Embedding      []float64     `bson:"embedding" json:"-"`
	EmbeddingModel string        `bson:"embeddingModel" json:"embeddingModel"`
	CreatedAt      time.Time     `bson:"createdAt" json:"createdAt"`
}

type RetrievedKnowledgeChunk struct {
	KnowledgeChunk `bson:",inline"`
	Score          float64 `bson:"score" json:"score"`
}
