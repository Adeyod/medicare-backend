package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Role string

const (
	AdminRole   Role = "ADMIN"
	PatientRole Role = "PATIENT"
	DoctorRole  Role = "DOCTOR"
)

type UserImage struct {
	URL      string `bson:"url" json:"url"`
	PublicId string `bson:"publicId" json:"publicId"`
}

type User struct {
	ID              bson.ObjectID `bson:"_id,omitempty" json:"id"`
	FirstName       string        `bson:"firstName" json:"firstName"`
	LastName        string        `bson:"lastName" json:"lastName"`
	Email           string        `bson:"email" json:"email"`
	Phone           string        `bson:"phone" json:"phone"`
	Password        string        `bson:"password" json:"-"`
	Role            Role          `bson:"role" json:"role"`
	IsActive        bool          `bson:"isActive" json:"isActive"`
	IsVerified      bool          `bson:"isVerified" json:"isVerified"`
	Image           *UserImage    `bson:"image,omitempty" json:"image,omitempty"`
	EmailVerifiedAt *time.Time    `bson:"emailVerifiedAt,omitempty" json:"emailVerifiedAt,omitempty"`
	CreatedAt       time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt       time.Time     `bson:"updatedAt" json:"updatedAt"`
}
