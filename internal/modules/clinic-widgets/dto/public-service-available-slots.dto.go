package dto

type PublicServiceAvailableSlot struct {
	StartAt          string   `json:"startAt"`
	EndAt            string   `json:"endAt"`
	Label            string   `json:"label"`
	AvailableDoctors []string `json:"availableDoctors"`
}

type PublicServiceAvailableSlotsResponse struct {
	ServiceID       string                       `json:"serviceId"`
	ServiceName     string                       `json:"serviceName"`
	Date            string                       `json:"date"`
	Timezone        string                       `json:"timezone"`
	DurationMinutes int                          `json:"durationMinutes"`
	Slots           []PublicServiceAvailableSlot `json:"slots"`
}
