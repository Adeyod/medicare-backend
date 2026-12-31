package dto

import (
	"github.com/Adeyod/medicare-backend/internal/modules/clinic-memberships/schema"
	doctorschema "github.com/Adeyod/medicare-backend/internal/modules/doctors/schema"
	userschema "github.com/Adeyod/medicare-backend/internal/modules/users/schema"
)

type ClinicDoctor struct {
	Membership schema.ClinicMembership     `json:"membership"`
	User       userschema.User             `json:"user"`
	Profile    *doctorschema.DoctorProfile `json:"profile"`
}

type ClinicDoctorListResponse struct {
	Doctors     []ClinicDoctor `json:"doctors"`
	TotalCounts int64          `json:"totalCounts"`
	TotalPages  int64          `json:"totalPages"`
}
