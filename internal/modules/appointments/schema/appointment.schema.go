package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type AppointmentStatus string

const (
	AppointmentPending   AppointmentStatus = "PENDING"
	AppointmentConfirmed AppointmentStatus = "CONFIRMED"
	AppointmentCancelled AppointmentStatus = "CANCELLED"
	AppointmentCompleted AppointmentStatus = "COMPLETED"
	AppointmentNoShow    AppointmentStatus = "NO_SHOW"
)

type Appointment struct {
	ID              bson.ObjectID  `bson:"_id,omitempty" json:"id"`
	ClinicID        bson.ObjectID  `bson:"clinicId" json:"clinicId"`
	ClinicPatientID bson.ObjectID  `bson:"clinicPatientId" json:"clinicPatientId"`
	DoctorUserID    *bson.ObjectID `bson:"doctorUserId,omitempty" json:"doctorUserId,omitempty"`

	AppointmentType string            `bson:"appointmentType" json:"appointmentType"`
	Status          AppointmentStatus `bson:"status" json:"status"`

	Title       string `bson:"title,omitempty" json:"title,omitempty"`
	Description string `bson:"description,omitempty" json:"description,omitempty"`

	StartAt  time.Time `bson:"startAt" json:"startAt"`
	EndAt    time.Time `bson:"endAt" json:"endAt"`
	Timezone string    `bson:"timezone" json:"timezone"`

	BufferMinutes int       `bson:"bufferMinutes" json:"bufferMinutes"`
	ReservedEndAt time.Time `bson:"reservedEndAt" json:"reservedEndAt"`

	CreatedBy *bson.ObjectID `bson:"createdBy,omitempty" json:"createdBy,omitempty"`

	CancelledAt        *time.Time     `bson:"cancelledAt,omitempty" json:"cancelledAt,omitempty"`
	CancelledBy        *bson.ObjectID `bson:"cancelledBy,omitempty" json:"cancelledBy,omitempty"`
	CancellationReason string         `bson:"cancellationReason,omitempty" json:"cancellationReason,omitempty"`

	ClinicServiceID        *bson.ObjectID `bson:"clinicServiceId,omitempty" json:"clinicServiceId,omitempty"`
	ServiceName            string         `bson:"serviceName,omitempty" json:"serviceName,omitempty"`
	ServiceDurationMinutes int            `bson:"serviceDurationMinutes,omitempty" json:"serviceDurationMinutes,omitempty"`
	ConsultationFee        float64        `bson:"consultationFee,omitempty" json:"consultationFee,omitempty"`
	Currency               string         `bson:"currency,omitempty" json:"currency,omitempty"`

	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
}
