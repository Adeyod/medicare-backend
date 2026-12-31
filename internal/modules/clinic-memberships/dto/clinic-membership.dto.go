package dto

import (
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships/schema"
	userschema "github.com/Adeyod/medicare-backend/internal/modules/users/schema"
)

type CreateClinicMembershipDto struct {
	UserID string                  `json:"userId" binding:"required"`
	Role   schema.ClinicMemberRole `json:"role" binding:"required,oneof=CLINIC_ADMIN DOCTOR RECEPTIONIST STAFF"`
}

type ClinicMember struct {
	schema.ClinicMembership
	User userschema.User `json:"user"`
}

type ClinicMembershipListResponse struct {
	Memberships []ClinicMember `json:"memberships"`
	TotalCounts int64          `json:"totalCounts"`
	TotalPages  int64          `json:"totalPages"`
}
