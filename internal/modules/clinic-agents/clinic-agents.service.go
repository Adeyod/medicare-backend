package clinicagents

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/clinic-agents/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-agents/repository"
	schema "github.com/Adeyod/medicare-backend/internal/modules/clinic-agents/schema"
	clinics "github.com/Adeyod/medicare-backend/internal/modules/clinics"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClinicAgentsService struct {
	repository     *repository.ClinicAgentRepository
	clinicsService *clinics.ClinicsService
}

func NewClinicAgentsService(
	agentRepository *repository.ClinicAgentRepository,
	clinicsService *clinics.ClinicsService,
) *ClinicAgentsService {
	return &ClinicAgentsService{
		repository:     agentRepository,
		clinicsService: clinicsService,
	}
}

func validModelProvider(provider schema.ModelProvider) bool {
	switch provider {
	case schema.OllamaProvider,
		schema.OpenAIProvider,
		schema.AnthropicProvider,
		schema.GeminiProvider,
		schema.OpenRouterProvider,
		schema.GoogleProvider:
		return true
	default:
		return false
	}
}

func validAgentStatus(status schema.AgentStatus) bool {
	return status == schema.AgentDraft || status == schema.AgentActive || status == schema.AgentInactive

}

func (service *ClinicAgentsService) validateClinic(
	ctx context.Context,
	clinicID bson.ObjectID,
) error {
	if clinicID.IsZero() {
		return apperrors.BadRequest("Invalid clinic ID.")
	}

	_, err := service.clinicsService.FindActiveByID(ctx, clinicID)

	return err
}

func (service *ClinicAgentsService) Create(
	ctx context.Context,
	clinicID bson.ObjectID,
	createdBy bson.ObjectID,
	input dto.CreateClinicAgentDto,
) (*schema.ClinicAgent, error) {
	if err := service.validateClinic(ctx, clinicID); err != nil {
		return nil, err
	}

	if createdBy.IsZero() {
		return nil, apperrors.BadRequest("Authentication is required.")
	}

	name := strings.TrimSpace(input.Name)
	systemPrompt := strings.TrimSpace(input.SystemPrompt)
	welcomeMessage := strings.TrimSpace(input.WelcomeMessage)
	fallbackMessage := strings.TrimSpace(input.FallbackMessage)
	model := strings.TrimSpace(input.Model)
	description := strings.TrimSpace(input.Description)

	if len(name) < 2 || len(name) > 100 {
		return nil, apperrors.BadRequest("Agent name must contain between 2 and 100 characters.")
	}

	if len(systemPrompt) < 10 {
		return nil, apperrors.BadRequest("System prompt must contain at least 10 characters.")
	}

	if welcomeMessage == "" {
		return nil, apperrors.BadRequest("Welcome message is required.")
	}

	if fallbackMessage == "" {
		fallbackMessage = "I'm sorry, I don't have verified information about that. Please contact our clinic reception for assistance."
	}

	if model == "" {
		return nil, apperrors.BadRequest("AI model is required.")
	}

	if !validModelProvider(input.ModelProvider) {
		return nil, apperrors.BadRequest("Unsupported AI model provider.")
	}

	temperature := 0.5
	if input.Temperature != nil {
		temperature = *input.Temperature
	}

	if temperature < 0 || temperature > 2 {
		return nil, apperrors.BadRequest("Temperature must be between 0 and 2")
	}

	maxTokens := 1024
	if input.MaxTokens != nil {
		maxTokens = *input.MaxTokens
	}

	if maxTokens < 1 || maxTokens > 16384 {
		return nil, apperrors.BadRequest("Maximum tokens must be between 1 and 16384.")
	}

	now := time.Now().UTC()

	agent := &schema.ClinicAgent{
		ID:              bson.NewObjectID(),
		ClinicID:        clinicID,
		Name:            name,
		Description:     description,
		SystemPrompt:    systemPrompt,
		WelcomeMessage:  welcomeMessage,
		FallbackMessage: fallbackMessage,
		ModelProvider:   input.ModelProvider,
		Model:           model,
		Temperature:     temperature,
		MaxTokens:       maxTokens,
		Status:          schema.AgentDraft,
		CreatedBy:       createdBy,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	return service.repository.Create(ctx, agent)
}

func (service *ClinicAgentsService) FindByID(
	ctx context.Context,
	clinicID bson.ObjectID,
	agentID bson.ObjectID,
) (*schema.ClinicAgent, error) {
	if err := service.validateClinic(ctx, clinicID); err != nil {
		return nil, err
	}

	if agentID.IsZero() {
		return nil, apperrors.BadRequest("Invalid agent ID")
	}

	agent, err := service.repository.FindByID(ctx, clinicID, agentID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("AI agent not found.")
		}

		return nil, err
	}

	return agent, nil
}

func (service *ClinicAgentsService) FindByClinicID(
	ctx context.Context,
	clinicID bson.ObjectID,
	page int,
	limit int,
) ([]schema.ClinicAgent, int64, error) {
	if err := service.validateClinic(ctx, clinicID); err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	return service.repository.FindByClinicID(ctx, clinicID, page, limit)
}

func (service *ClinicAgentsService) Update(
	ctx context.Context,
	clinicID bson.ObjectID,
	agentID bson.ObjectID,
	input dto.UpdateClinicAgentDto,
) (*schema.ClinicAgent, error) {
	agent, err := service.FindByID(ctx, clinicID, agentID)
	if err != nil {
		return nil, err
	}

	updateFields := bson.M{}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if len(name) < 2 || len(name) > 100 {
			return nil, apperrors.BadRequest("Agent name must contain between 2 and 100 characters.")
		}
		updateFields["name"] = name
	}

	if input.Description != nil {
		updateFields["description"] = input.Description
	}

	if input.SystemPrompt != nil {
		prompt := strings.TrimSpace(*input.SystemPrompt)
		if len(prompt) < 10 {
			return nil, apperrors.BadRequest("System prompt must contain at least 10 characters")
		}

		updateFields["systemPrompt"] = prompt
	}

	if input.WelcomeMessage != nil {
		message := strings.TrimSpace(*input.WelcomeMessage)

		if message == "" {
			return nil, apperrors.BadRequest("Welcome message cannot be empty")
		}

		updateFields["welcomeMessage"] = message
	}
	if input.FallbackMessage != nil {
		fallbackMsg := strings.TrimSpace(*input.FallbackMessage)

		if fallbackMsg == "" {
			return nil, apperrors.BadRequest("Welcome message cannot be empty")
		}

		updateFields["fallbackMessage"] = fallbackMsg
	}

	if input.ModelProvider != nil {
		if !validModelProvider(*input.ModelProvider) {
			return nil, apperrors.BadRequest("Unsupported AI model provider")
		}

		updateFields["modelProvider"] = *input.ModelProvider
	}

	if input.Model != nil {
		model := strings.TrimSpace(*input.Model)
		if model == "" {
			return nil, apperrors.BadRequest("AI Model cannot be empty.")
		}

		updateFields["model"] = model
	}

	if input.Temperature != nil {
		if *input.Temperature < 0 || *input.Temperature > 2 {
			return nil, apperrors.BadRequest("Temperature must be between 0 and 2")
		}

		updateFields["temperature"] = *input.Temperature
	}

	if input.MaxTokens != nil {
		if *input.MaxTokens < 1 || *input.MaxTokens > 16384 {
			return nil, apperrors.BadRequest("Maximum tokens must be between 1 and 16384")
		}

		updateFields["maxTokens"] = *input.MaxTokens
	}

	if len(updateFields) == 0 {
		return nil, apperrors.BadRequest("No fields were provided for update.")
	}

	_ = agent
	updateFields["updatedAt"] = time.Now().UTC()

	updatedAgent, err := service.repository.Update(
		ctx,
		clinicID,
		agentID,
		bson.M{"$set": updateFields},
	)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.NotFound("AI agent not found.")
		}

		return nil, err
	}

	return updatedAgent, nil
}

func (service *ClinicAgentsService) UpdateStatus(
	ctx context.Context,
	clinicID bson.ObjectID,
	agentID bson.ObjectID,
	status schema.AgentStatus,
) (*schema.ClinicAgent, error) {
	agent, err := service.FindByID(ctx, clinicID, agentID)
	if err != nil {
		return nil, err
	}

	if !validAgentStatus(status) {
		return nil, apperrors.BadRequest("Invalid agent status")
	}

	if status == schema.AgentActive {
		if strings.TrimSpace(agent.SystemPrompt) == "" ||
			strings.TrimSpace(agent.Model) == "" ||
			!validModelProvider(agent.ModelProvider) {
			return nil, apperrors.BadRequest("Complete the agent configuration before activating it.")
		}
	}

	update := bson.M{
		"$set": bson.M{
			"status":    status,
			"updatedAt": time.Now().UTC(),
		},
	}

	return service.repository.Update(
		ctx,
		clinicID,
		agentID,
		update,
	)
}

func (service *ClinicAgentsService) Delete(
	ctx context.Context,
	clinicID bson.ObjectID,
	agentID bson.ObjectID,
) error {
	_, err := service.FindByID(ctx, clinicID, agentID)

	if err != nil {
		return err
	}

	err = service.repository.SoftDelete(ctx, clinicID, agentID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return apperrors.NotFound("AI agent not found.")
		}
		return err
	}

	return nil
}
