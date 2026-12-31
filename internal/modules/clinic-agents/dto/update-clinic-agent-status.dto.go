package dto

import "github.com/Adeyod/medicare-backend/internal/modules/clinic-agents/schema"

type UpdateClinicAgentStatusDto struct {
	Status schema.AgentStatus `json:"status" binding:"required"`
}
