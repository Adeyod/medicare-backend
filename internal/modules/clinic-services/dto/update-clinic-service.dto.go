package dto

type UpdateClinicServiceDto struct {
	Name                      *string   `json:"name"`
	Description               *string   `json:"description"`
	RequiredSpecializations   *[]string `json:"requiredSpecializations"`
	SupportedAppointmentTypes *[]string `json:"supportedAppointmentTypes"`
	BufferMinutes *int `json:"bufferMinutes"`
	DurationMinutes           *int      `json:"durationMinutes"`
	ConsultationFee           *float64  `json:"consultationFee"`
	Currency                  *string   `json:"currency"`
}
