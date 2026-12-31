package provider

import (
	"context"
	"fmt"
	"strings"

	clinicagentschema "github.com/Adeyod/medicare-backend/internal/modules/clinic-agents/schema"
)

type ProviderRouter struct {
	ollama     AIProvider
	openRouter AIProvider
}

func NewProviderRouter(
	ollama AIProvider,
	openRouter AIProvider,
) *ProviderRouter {
	return &ProviderRouter{
		ollama:     ollama,
		openRouter: openRouter,
	}
}

func (router *ProviderRouter) Generate(
	ctx context.Context,
	agent *clinicagentschema.ClinicAgent,
	messages []ChatMessage,
) (string, error) {
	if agent == nil {
		return "", fmt.Errorf("AI agent is required")
	}

	switch strings.ToUpper(strings.TrimSpace(string(agent.ModelProvider))) {
	case "OLLAMA":
		if router.ollama == nil {
			return "", fmt.Errorf("Ollama provider is not configured")
		}

		return router.ollama.Generate(ctx, agent, messages)

	case "OPENROUTER":
		if router.openRouter == nil {
			return "", fmt.Errorf("OpenRouter provider is not configured")
		}

		return router.openRouter.Generate(ctx, agent, messages)

	default:
		return "", fmt.Errorf(
			"unsupported AI provider: %s",
			agent.ModelProvider,
		)
	}
}
