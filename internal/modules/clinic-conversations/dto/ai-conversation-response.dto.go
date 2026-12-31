package dto

import clinicconversationschema "github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/schema"

type AIBookingIntent string

const (
	AIBookingIntentNone                     AIBookingIntent = "NONE"
	AIBookingIntentRequestBooking           AIBookingIntent = "REQUEST_BOOKING"
	AIBookingIntentProvideBookingPreference AIBookingIntent = "PROVIDE_BOOKING_PREFERENCE"
	AIBookingIntentSelectAppointmentSlot    AIBookingIntent = "SELECT_APPOINTMENT_SLOT"
	AIBookingIntentProvideGuestDetails      AIBookingIntent = "PROVIDE_GUEST_DETAILS"
	AIBookingIntentConfirmBooking           AIBookingIntent = "CONFIRM_BOOKING"
)

type AIServiceAssessment struct {
	Status   clinicconversationschema.ServiceAssessmentStatus `json:"status"`
	Service  string                                           `json:"service"`
	Evidence string                                           `json:"evidence"`
}

type AIBookingDetails struct {
	RequestedService    string `json:"requestedService"`
	RequestedSpecialization string `json:"requestedSpecialization"`
	DoctorPreference    string `json:"doctorPreference"`
	DoctorName          string `json:"doctorName"`
	AppointmentType     string `json:"appointmentType"`
	PreferredDate       string `json:"preferredDate"`
	SelectedSlotStartAt string `json:"selectedSlotStartAt"`

	// Guest contact information.
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
}

type AIConversationResponse struct {
	Message           string              `json:"message"`
	ServiceAssessment AIServiceAssessment `json:"serviceAssessment"`
	BookingIntent     AIBookingIntent     `json:"bookingIntent"`
	BookingDetails    AIBookingDetails    `json:"bookingDetails"`
}
