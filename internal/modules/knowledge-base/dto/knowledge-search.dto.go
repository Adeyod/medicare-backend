package dto

type KnowledgeSearchDto struct {
	Query string `json:"query" binding:"required,min=2,max=5000"`
	Limit int    `json:"limit" binding:"omitempty,min=1,max=20"`
}
