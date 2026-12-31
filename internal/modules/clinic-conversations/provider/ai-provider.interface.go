package provider

import (
	"context"

	clinagentschema "github.com/Adeyod/medicare-backend/internal/modules/clinic-agents/schema"
)

type ChatMessage struct {
	Role    string
	Content string
}

type AIProvider interface {
	Generate(
		ctx context.Context,
		agent *clinagentschema.ClinicAgent,
		message []ChatMessage,
	) (string, error)
}
