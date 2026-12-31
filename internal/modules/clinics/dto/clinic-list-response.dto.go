package dto

import "github.com/Adeyod/medicare-backend/internal/modules/clinics/schema"

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"totalPages"`
}

type ClinicListResponse struct {
	Clinics    []schema.Clinic `json:"clinics"`
	Pagination PaginationMeta  `json:"pagination"`
}
