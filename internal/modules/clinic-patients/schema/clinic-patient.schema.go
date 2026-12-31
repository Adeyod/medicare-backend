package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ClinicPatientStatus string

const (
	ClinicPatientActive   ClinicPatientStatus = "ACTIVE"
	ClinicPatientInactive ClinicPatientStatus = "INACTIVE"
)

type ClinicPatientSource string

const (
	ClinicPatientSourceClinicAdmin    ClinicPatientSource = "CLINIC_ADMIN"
	ClinicPatientSourceWebsiteBooking ClinicPatientSource = "WEBSITE_BOOKING"
	ClinicPatientSourceExternalWidget ClinicPatientSource = "EXTERNAL_WIDGET"
)

type ClinicPatient struct {
	ID        bson.ObjectID  `bson:"_id,omitempty" json:"id"`
	ClinicID  bson.ObjectID  `bson:"clinicId" json:"clinicId"`
	UserID    *bson.ObjectID `bson:"userId,omitempty" json:"userId,omitempty"`
	FirstName string         `bson:"firstName" json:"firstName"`
	LastName  string         `bson:"lastName" json:"lastName"`
	Phone     string         `bson:"phone" json:"phone"`
	Email     string         `bson:"email" json:"email"`

	Status  ClinicPatientStatus `bson:"status" json:"status"`
	Source  ClinicPatientSource `bson:"source" json:"source"`
	AddedBy *bson.ObjectID      `bson:"addedBy" json:"addedBy"`

	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
}
