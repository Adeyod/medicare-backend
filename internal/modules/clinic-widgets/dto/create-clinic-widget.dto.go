package dto

type CreateClinicWidgetDto struct {
	AgentID        string   `json:"agentId" binding:"required"`
	Name           string   `json:"name" binding:"required,min=2,max=100"`
	AllowedDomains []string `json:"allowedDomains" binding:"omitempty,max=20,dive,min=1,max=255"`
}
