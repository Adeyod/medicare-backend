package clinicconversations

import (
	_ "embed"
	"strings"
)

//go:embed prompts/clinic-conversation.system.md
var clinicConversationSystemPrompt string

func buildClinicConversationSystemPrompt(
	agentInstructions string,
	servicesContext string,
	bookingDraftContext string,
	knowledgeContext string,
) string {
	replacer := strings.NewReplacer(
		"{{AGENT_INSTRUCTIONS}}", agentInstructions,
		"{{ACTIVE_BOOKABLE_SERVICES}}", servicesContext,
		"{{CURRENT_BOOKING_DRAFT}}", bookingDraftContext,
		"{{CLINIC_KNOWLEDGE}}", knowledgeContext,
	)

	return replacer.Replace(clinicConversationSystemPrompt)
}
