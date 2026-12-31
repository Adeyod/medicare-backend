package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type AgentStatus string

const (
	AgentDraft    AgentStatus = "DRAFT"
	AgentActive   AgentStatus = "ACTIVE"
	AgentInactive AgentStatus = "INACTIVE"
)

type ModelProvider string

const (
	OllamaProvider     ModelProvider = "OLLAMA"
	OpenAIProvider     ModelProvider = "OPENAI"
	AnthropicProvider  ModelProvider = "ANTHROPIC"
	GoogleProvider     ModelProvider = "GOOGLE"
	OpenRouterProvider ModelProvider = "OPENROUTER"
	GeminiProvider     ModelProvider = "GEMINI"
)

type ClinicAgent struct {
	ID              bson.ObjectID `bson:"_id,omitempty" json:"id"`
	ClinicID        bson.ObjectID `bson:"clinicId" json:"clinicId"`
	Name            string        `bson:"name" json:"name"`
	Description     string        `bson:"description" json:"description"`
	SystemPrompt    string        `bson:"systemPrompt" json:"systemPrompt"`
	WelcomeMessage  string        `bson:"welcomeMessage" json:"welcomeMessage"`
	FallbackMessage string        `bson:"fallbackMessage" json:"fallbackMessage"`

	ModelProvider ModelProvider `bson:"modelProvider" json:"modelProvider"`
	Model         string        `bson:"model" json:"model"`
	Temperature   float64       `bson:"temperature" json:"temperature"`
	MaxTokens     int           `bson:"maxTokens" json:"maxTokens"`

	Status    AgentStatus   `bson:"status" json:"status"`
	CreatedBy bson.ObjectID `bson:"createdBy" json:"createdBy"`
	DeletedAt *time.Time    `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	CreatedAt time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time     `bson:"updatedAt" json:"updatedAt"`
}
