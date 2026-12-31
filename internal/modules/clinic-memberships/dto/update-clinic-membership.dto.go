package dto

import "github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships/schema"

type UpdateClinicMembershipDto struct {
	Role schema.ClinicMemberRole `json:"role" binding:"required,oneof=CLINIC_ADMIN DOCTOR RECEPTIONIST STAFF"`
}
