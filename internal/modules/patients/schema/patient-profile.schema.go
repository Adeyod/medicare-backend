package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type PatientGender string

const (
	MaleGender   PatientGender = "MALE"
	FemaleGender PatientGender = "FEMALE"
	OtherGender  PatientGender = "OTHER"
)

type PatientAddress struct {
	Street     string `bson:"street" json:"street"`
	City       string `bson:"city" json:"city"`
	State      string `bson:"state" json:"state"`
	Country    string `bson:"country" json:"country"`
	PostalCode string `bson:"postalCode,omitempty" json:"postalCode,omitempty"`
}

type EmergencyContact struct {
	Name         string `bson:"name" json:"name"`
	Relationship string `bson:"relationship" json:"relationship"`
	Phone        string `bson:"phone" json:"phone"`
}

type PatientProfile struct {
	ID               bson.ObjectID     `bson:"_id,omitempty" json:"id"`
	UserID           bson.ObjectID     `bson:"userId" json:"userId"`
	DateOfBirth      *time.Time        `bson:"dateOfBirth,omitempty" json:"dateOfBirth,omitempty"`
	Gender           PatientGender     `bson:"gender,omitempty" json:"gender,omitempty"`
	Address          *PatientAddress   `bson:"address,omitempty" json:"address,omitempty"`
	EmergencyContact *EmergencyContact `bson:"emergencyContact,omitempty" json:"emergencyContact,omitempty"`
	CreatedAt        time.Time         `bson:"createdAt" json:"createdAt"`
	UpdatedAt        time.Time         `bson:"updatedAt" json:"updatedAt"`
}
