package dto

type UpdateClinicWidgetDto struct {
	AgentID        *string   `json:"agentId" binding:"omitempty"`
	Name           *string   `json:"name" binding:"omitempty,min=2,max=100"`
	AllowedDomains *[]string `json:"allowedDomains" binding:"omitempty,max=20,dive,min=1,max=255"`
}
