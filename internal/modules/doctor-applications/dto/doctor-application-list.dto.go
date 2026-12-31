package dto

import "github.com/Adeyod/medicare-backend/internal/modules/doctor-applications/schema"

type DoctorApplicationQueryDto struct {
	Page         int    `form:"page" binding:"omitempty,min=1"`
	Limit        int    `form:"limit" binding:"omitempty,min=1,max=100"`
	Status       string `form:"status" binding:"omitempty,oneof=PENDING UNDER_REVIEW APPROVED REJECTED"`
	SearchParams string `form:"searchParams" binding:"omitempty,max=100"`
}

type DoctorApplicationListResponse struct {
	Applications []*schema.DoctorApplication `json:"applications"`
	TotalCounts  int64                       `json:"totalCounts"`
	TotalPages   int64                       `json:"totalPages"`
}
