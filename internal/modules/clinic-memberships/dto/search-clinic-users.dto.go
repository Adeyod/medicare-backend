package dto

import (
	userschema "github.com/Adeyod/medicare-backend/internal/modules/users/schema"
)

type ClinicUserSearchResponse struct {
	Users       []userschema.User `json:"users"`
	TotalCounts int64             `json:"totalCounts"`
	TotalPages  int64             `json:"totalPages"`
}
