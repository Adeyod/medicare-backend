package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type KnowledgeSourceStatus string

const (
	KnowledgeSourceProcessing KnowledgeSourceStatus = "PROCESSING"
	KnowledgeSourceReady      KnowledgeSourceStatus = "READY"
	KnowledgeSourceFailed     KnowledgeSourceStatus = "FAILED"
)

type KnowledgeSource struct {
	ID          bson.ObjectID         `bson:"_id,omitempty" json:"id"`
	ClinicID    bson.ObjectID         `bson:"clinicId" json:"clinicId"`
	Title       string                `bson:"title" json:"title"`
	Description string                `bson:"description,omitempty" json:"description,omitempty"`
	Category    string                `bson:"category,omitempty" json:"category,omitempty"`
	Content     string                `bson:"content" json:"-"`
	Status      KnowledgeSourceStatus `bson:"status" json:"status"`
	Error       string                `bson:"error,omitempty" json:"error,omitempty"`
	ChunkCount  int                   `bson:"chunkCount" json:"chunkCount"`
	CreatedAt   time.Time             `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time             `bson:"updatedAt" json:"updatedAt"`
}
