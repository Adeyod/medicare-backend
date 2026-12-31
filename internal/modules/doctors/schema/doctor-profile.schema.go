package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type DoctorProfile struct {
	ID                    bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID                bson.ObjectID `bson:"userId" json:"userId"`
	ProfessionalTitle     string        `bson:"professionalTitle" json:"professionalTitle"`
	Specializations       []string      `bson:"specializations" json:"specializations"`
	PrimarySpecialization string        `bson:"primarySpecialization" json:"primarySpecialization"`
	Bio                   string        `bson:"bio,omitempty" json:"bio"`
	CreatedAt             time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt             time.Time     `bson:"updatedAt" json:"updatedAt"`
}
