package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type BusinessType string

const (
	ClinicBusiness   BusinessType = "CLINIC"
	DentalBusiness   BusinessType = "DENTAL"
	SpaBusiness      BusinessType = "SPA"
	HospitalBusiness BusinessType = "HOSPITAL"
	WellnessBusiness BusinessType = "WELLNESS"
	OtherBusiness    BusinessType = "OTHER"
)

type AppointmentType string

const (
	InPersonAppointment AppointmentType = "IN_PERSON"
	OnlineAppointment   AppointmentType = "ONLINE"
)

type ClinicStatus string

const (
	ClinicActive   ClinicStatus = "ACTIVE"
	ClinicInactive ClinicStatus = "INACTIVE"
	ClinicPending  ClinicStatus = "PENDING"
)

type DaySchedule struct {
	IsOpen    bool   `bson:"isOpen" json:"isOpen"`
	OpenTime  string `bson:"openTime,omitempty" json:"openTime,omitempty"`
	CloseTime string `bson:"closeTime,omitempty" json:"closeTime,omitempty"`
}

type WeeklySchedule struct {
	Monday    DaySchedule `bson:"monday" json:"monday"`
	Tuesday   DaySchedule `bson:"tuesday" json:"tuesday"`
	Wednesday DaySchedule `bson:"wednesday" json:"wednesday"`
	Thursday  DaySchedule `bson:"thursday" json:"thursday"`
	Friday    DaySchedule `bson:"friday" json:"friday"`
	Saturday  DaySchedule `bson:"saturday" json:"saturday"`
	Sunday    DaySchedule `bson:"sunday" json:"sunday"`
}

type BookingSettings struct {
	AllowGuestBooking          bool           `bson:"allowGuestBooking" json:"allowGuestBooking"`
	RequireEmailVerification   bool           `bson:"requireEmailVerification" json:"requireEmailVerification"`
	RequirePhoneVerification   bool           `bson:"requirePhoneVerification" json:"requirePhoneVerification"`
	AppointmentDurationMinutes int            `bson:"appointmentDurationMinutes" json:"appointmentDurationMinutes"`
	WeeklySchedule             WeeklySchedule `bson:"weeklySchedule" json:"weeklySchedule"`
}

type Clinic struct {
	ID                        bson.ObjectID     `bson:"_id,omitempty" json:"id"`
	Name                      string            `bson:"name" json:"name"`
	Slug                      string            `bson:"slug" json:"slug"`
	BusinessType              BusinessType      `bson:"businessType" json:"businessType"`
	OwnerID                   bson.ObjectID     `bson:"ownerId" json:"ownerId"`
	Timezone                  string            `bson:"timezone" json:"timezone"`
	DefaultAppointmentType    AppointmentType   `bson:"defaultAppointmentType" json:"defaultAppointmentType"`
	SupportedAppointmentTypes []AppointmentType `bson:"supportedAppointmentTypes" json:"supportedAppointmentTypes"`
	BookingSettings           BookingSettings   `bson:"bookingSettings" json:"bookingSettings"`
	Status                    ClinicStatus      `bson:"status" json:"status"`
	DeletedAt                 *time.Time        `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	CreatedAt                 time.Time         `bson:"createdAt" json:"createdAt"`
	UpdatedAt                 time.Time         `bson:"updatedAt" json:"updatedAt"`
}
