package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ClinicMemberRole string

const (
	// OwnerRole ClinicMemberRole = "OWNER"
	ClinicAdminRole  ClinicMemberRole = "CLINIC_ADMIN"
	DoctorRole       ClinicMemberRole = "DOCTOR"
	ReceptionistRole ClinicMemberRole = "RECEPTIONIST"
	StaffRole        ClinicMemberRole = "STAFF"
)

type MembershipStatus string

const (
	MembershipActive  MembershipStatus = "ACTIVE"
	MembershipPending MembershipStatus = "PENDING"
	MembershipRevoked MembershipStatus = "REVOKED"
)

type ClinicMembership struct {
	ID        bson.ObjectID    `bson:"_id,omitempty" json:"id"`
	ClinicID  bson.ObjectID    `bson:"clinicId" json:"clinicId"`
	UserID    bson.ObjectID    `bson:"userId" json:"userId"`
	Role      ClinicMemberRole `bson:"role" json:"role"`
	Status    MembershipStatus `bson:"status" json:"status"`
	CreatedBy bson.ObjectID    `bson:"createdBy" json:"createdBy"`
	CreatedAt time.Time        `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time        `bson:"updatedAt" json:"updatedAt"`
	RevokedAt *time.Time       `bson:"revokedAt,omitempty" json:"revokedAt,omitempty"`
}

func IsValidClinicMemberRole(role ClinicMemberRole) bool {
	switch role {
	case ClinicAdminRole, DoctorRole, ReceptionistRole, StaffRole:
		return true
	default:
		return false
	}
}
