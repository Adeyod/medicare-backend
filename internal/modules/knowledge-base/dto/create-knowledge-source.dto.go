package dto

type CreateKnowledgeSourceDto struct {
	Title       string `json:"title" binding:"required,min=2,max=200"`
	Description string `json:"description" binding:"omitempty,max=500"`
	Category    string `json:"category" binding:"omitempty,max=100"`
	Content     string `json:"content" binding:"required,min=20,max=200000"`
}
