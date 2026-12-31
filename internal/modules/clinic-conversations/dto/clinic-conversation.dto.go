package dto

import "github.com/Adeyod/medicare-backend/internal/modules/clinic-conversations/schema"

type ConversationActionType string

const (
	ActionNone                      ConversationActionType = "NONE"
	ActionCollectBookingPreferences ConversationActionType = "COLLECT_BOOKING_PREFERENCES"
	ActionShowAvailableSlots        ConversationActionType = "SHOW_AVAILABLE_SLOTS"
	ActionShowBookingForm           ConversationActionType = "SHOW_BOOKING_FORM"
	ActionBookingCreated            ConversationActionType = "BOOKING_CREATED"
)

type ServiceAssessment struct {
	Status  schema.ServiceAssessmentStatus `json:"status"`
	Service string                         `json:"service,omitempty"`
}

type AvailableAppointmentSlot struct {
	StartAt          string   `json:"startAt"`
	EndAt            string   `json:"endAt"`
	Label            string   `json:"label"`
	AvailableDoctors []string `json:"availableDoctors"`
}

type ConversationAction struct {
	Type            ConversationActionType     `json:"type"`
	ServiceID       string                     `json:"serviceId,omitempty"`
	ServiceName     string                     `json:"serviceName,omitempty"`
	Date            string                     `json:"date,omitempty"`
	Timezone        string                     `json:"timezone,omitempty"`
	DurationMinutes int                        `json:"durationMinutes,omitempty"`
	AvailableSlots  []AvailableAppointmentSlot `json:"availableSlots,omitempty"`
}

type SendPublicMessageDto struct {
	ConversationID      string `json:"conversationId"`
	SessionToken        string `json:"sessionToken"`
	Message             string `json:"message" binding:"required,min=1,max=4000"`
	SelectedSlotStartAt string `json:"selectedSlotStartAt" binding:"omitempty"`
}

type PublicMessageResponse struct {
	ConversationID     string             `json:"conversationId"`
	SessionToken       string             `json:"sessionToken,omitempty"`
	UserMessage        any                `json:"userMessage"`
	AssistantMessage   any                `json:"assistantMessage"`
	ServiceAssessment  ServiceAssessment  `json:"serviceAssessment"`
	ConversationAction ConversationAction `json:"conversationAction"`
}
