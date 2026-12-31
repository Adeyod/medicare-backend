package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ConversationChannel string

const (
	WebsiteChannel        ConversationChannel = "WEBSITE"
	ExternalWidgetChannel ConversationChannel = "EXTERNAL_WIDGET"
)

type ConversationStatus string

const (
	ConversationActive ConversationStatus = "ACTIVE"
	ConversationClosed ConversationStatus = "CLOSED"
)

type ServiceAssessmentStatus string

const (
	ServiceSupported    ServiceAssessmentStatus = "SUPPORTED"
	ServiceNotSupported ServiceAssessmentStatus = "NOT_SUPPORTED"
	ServiceUnknown      ServiceAssessmentStatus = "UNKNOWN"
)

type ConversationServiceAssessment struct {
	Status    ServiceAssessmentStatus `bson:"status" json:"status"`
	Service   string                  `bson:"service,omitempty" json:"service,omitempty"`
	Evidence  string                  `bson:"evidence,omitempty" json:"-"`
	UpdatedAt time.Time               `bson:"updatedAt" json:"updatedAt"`
}

type BookingProgress string

const (
	BookingNotStarted            BookingProgress = "NOT_STARTED"
	BookingCollectingPreferences BookingProgress = "COLLECTING_PREFERENCES"
	BookingSelectingSlot         BookingProgress = "SELECTING_SLOT"
	BookingAwaitingDetails       BookingProgress = "AWAITING_DETAILS"
	BookingAwaitingConfirmation  BookingProgress = "AWAITING_CONFIRMATION"
	BookingCompleted             BookingProgress = "COMPLETED"
)

// BookingDraft stores temporary guest booking information.
// An appointment is only created after explicit guest confirmation.
type BookingDraft struct {
	ClinicServiceID   bson.ObjectID `bson:"clinicServiceId,omitempty" json:"-"`
	ClinicServiceName string        `bson:"clinicServiceName,omitempty" json:"-"`

	// ANY means the guest has no doctor preference.
	// SPECIFIC means DoctorUserID identifies the preferred doctor.
	DoctorPreference string        `bson:"doctorPreference,omitempty" json:"-"`
	DoctorUserID     bson.ObjectID `bson:"doctorUserId,omitempty" json:"-"`

	AppointmentType string `bson:"appointmentType,omitempty" json:"-"`

	// Expected format: YYYY-MM-DD.
	PreferredDate string `bson:"preferredDate,omitempty" json:"-"`

	// Selected appointment slot start time in RFC3339 format.
	SelectedSlotStartAt string `bson:"selectedSlotStartAt,omitempty" json:"-"`

	// Guest contact information.
	FirstName string `bson:"firstName,omitempty" json:"-"`
	LastName  string `bson:"lastName,omitempty" json:"-"`
	Phone     string `bson:"phone,omitempty" json:"-"`
	Email     string `bson:"email,omitempty" json:"-"`

	// Set after the appointment has been successfully created.
	// Useful for preventing duplicate appointment creation.
	AppointmentID bson.ObjectID `bson:"appointmentId,omitempty" json:"-"`

	UpdatedAt time.Time `bson:"updatedAt" json:"-"`
}

type ClinicConversation struct {
	ID                bson.ObjectID                  `bson:"_id,omitempty" json:"id"`
	ClinicID          bson.ObjectID                  `bson:"clinicId" json:"clinicId"`
	WidgetID          bson.ObjectID                  `bson:"widgetId" json:"widgetId"`
	AgentID           bson.ObjectID                  `bson:"agentId" json:"agentId"`
	UserID            bson.ObjectID                  `bson:"userId,omitempty" json:"userId,omitempty"`
	SessionTokenHash  string                         `bson:"sessionTokenHash" json:"-"`
	Channel           ConversationChannel            `bson:"channel" json:"channel"`
	Status            ConversationStatus             `bson:"status" json:"status"`
	ServiceAssessment *ConversationServiceAssessment `bson:"serviceAssessment,omitempty" json:"-"`
	BookingProgress   BookingProgress                `bson:"bookingProgress,omitempty" json:"-"`
	BookingDraft      *BookingDraft                  `bson:"bookingDraft,omitempty" json:"-"`
	LastMessageAt     time.Time                      `bson:"lastMessageAt" json:"lastMessageAt"`
	CreatedAt         time.Time                      `bson:"createdAt" json:"createdAt"`
	UpdatedAt         time.Time                      `bson:"updatedAt" json:"updatedAt"`
}
