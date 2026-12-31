package dto

type CreateClinicServiceDto struct {
	Name                      string   `json:"name" binding:"required,min=2,max=120"`
	Description               string   `json:"description" binding:"required,min=1,max=2000"`
	RequiredSpecializations   []string `json:"requiredSpecializations" binding:"required,min=1,dive,required"`
	SupportedAppointmentTypes []string `json:"supportedAppointmentTypes" binding:"required,min=1,dive,required"`
	DurationMinutes           int      `json:"durationMinutes" binding:"required,min=15,max=240"`
	BufferMinutes *int `json:"bufferMinutes" binding:"omitempty,min=0,max=120"`
	ConsultationFee           float64  `json:"consultationFee" binding:"min=0"`
	Currency                  string   `json:"currency" binding:"required,len=3"`
}
