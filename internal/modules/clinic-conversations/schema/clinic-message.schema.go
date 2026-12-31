package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type MessageRole string

const (
	UserMessageRole      MessageRole = "USER"
	AssistantMessageRole MessageRole = "ASSISTANT"
)

type ClinicMessage struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"id"`
	ClinicID       bson.ObjectID `bson:"clinicId" json:"clinicId"`
	ConversationID bson.ObjectID `bson:"conversationId" json:"conversationId"`
	AgentID        bson.ObjectID `bson:"agentId" json:"agentId"`
	Role           MessageRole   `bson:"role" json:"role"`
	Content        string        `bson:"content" json:"content"`
	CreatedAt      time.Time     `bson:"createdAt" json:"createdAt"`
}
