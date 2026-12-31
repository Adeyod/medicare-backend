package dto

import "github.com/Adeyod/medicare-backend/internal/modules/clinic-agents/schema"

type CreateClinicAgentDto struct {
	Name            string               `json:"name" binding:"required,min=2,max=100"`
	Description     string               `json:"description" binding:"omitempty,max=500"`
	SystemPrompt    string               `json:"systemPrompt" binding:"required,min=10,max=10000"`
	WelcomeMessage  string               `json:"welcomeMessage" binding:"required,min=2,max=500"`
	FallbackMessage string               `json:"fallbackMessage" binding:"omitempty,max=500"`
	ModelProvider   schema.ModelProvider `json:"modelProvider" binding:"required"`
	Model           string               `json:"model" binding:"required,min=1,max=100"`
	Temperature     *float64             `json:"temperature" binding:"omitempty,gte=0,lte=2"`
	MaxTokens       *int                 `json:"maxTokens" binding:"omitempty,min=1,max=16384"`
}
