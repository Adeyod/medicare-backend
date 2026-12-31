package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ClinicService struct {
	ID                        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	ClinicID                  bson.ObjectID `bson:"clinicId" json:"clinicId"`
	Name                      string        `bson:"name" json:"name"`
	Description               string        `bson:"description" json:"description"`
	RequiredSpecializations   []string      `bson:"requiredSpecializations" json:"requiredSpecializations"`
	SupportedAppointmentTypes []string      `bson:"supportedAppointmentTypes" json:"supportedAppointmentTypes"`
	DurationMinutes           int           `bson:"durationMinutes" json:"durationMinutes"`
	BufferMinutes int `bson:"bufferMinutes" json:"bufferMinutes"`
	ConsultationFee           float64       `bson:"consultationFee" json:"consultationFee"`
	Currency                  string        `bson:"currency" json:"currency"`
	IsActive                  bool          `bson:"isActive" json:"isActive"`
	CreatedBy                 bson.ObjectID `bson:"createdBy" json:"createdBy"`
	CreatedAt                 time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt                 time.Time     `bson:"updatedAt" json:"updatedAt"`
	DeletedAt                 time.Time     `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
}
