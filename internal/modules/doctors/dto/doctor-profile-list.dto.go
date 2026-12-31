package dto

import "github.com/Adeyod/medicare-backend/internal/modules/doctors/schema"

type DoctorProfileListResponse struct {
	Doctors     []*schema.DoctorProfile `json:"doctors"`
	TotalCounts int64                   `json:"totalCounts"`
	TotalPages  int64                   `json:"totalPages"`
}
