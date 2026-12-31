package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type DoctorApplicationStatus string

const (
	ApplicationPending     DoctorApplicationStatus = "PENDING"
	ApplicationUnderReview DoctorApplicationStatus = "UNDER_REVIEW"
	ApplicationApproved    DoctorApplicationStatus = "APPROVED"
	ApplicationRejected    DoctorApplicationStatus = "REJECTED"
)

type DoctorApplication struct {
	ID     bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID bson.ObjectID `bson:"userId" json:"userId"`

	Qualification      string   `bson:"qualification" json:"qualification"`
	Institution        string   `bson:"institution" json:"institution"`
	GraduationYear     int      `bson:"graduationYear" json:"graduationYear"`
	RegulatoryBody     string   `bson:"regulatoryBody" json:"regulatoryBody"`
	RegistrationNumber string   `bson:"registrationNumber" json:"registrationNumber"`
	AreasOfPractice    []string `bson:"areasOfPractice" json:"areasOfPractice"`

	SupportingDocuments []string                `bson:"supportingDocuments,omitempty" json:"supportingDocuments,omitempty"`
	Status              DoctorApplicationStatus `bson:"status" json:"status"`

	ReviewNote      string `bson:"reviewNote,omitempty" json:"reviewNote,omitempty"`
	RejectionReason string `bson:"rejectionReason,omitempty" json:"rejectionReason,omitempty"`

	ReviewedBy *bson.ObjectID `bson:"reviewedBy,omitempty" json:"reviewedBy,omitempty"`
	ReviewedAt *time.Time     `bson:"reviewedAt,omitempty" json:"reviewedAt,omitempty"`

	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
}
