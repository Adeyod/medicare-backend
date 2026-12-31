package dto

type ListAvailableSlotsDto struct {
	Date            string `form:"date" binding:"required"`
	DoctorUserID    string `form:"doctorUserId"`
	DurationMinutes int    `form:"durationMinutes" binding:"omitempty,min=15,max=240"`
	BufferMinutes   *int   `form:"bufferMinutes" json:"bufferMinutes,omitempty"`
}

type AvailableSlotDto struct {
	StartAt string `json:"startAt"`
	EndAt   string `json:"endAt"`
	Label   string `json:"label"`
}

type AvailableSlotsResponseDto struct {
	Date            string             `json:"date"`
	Timezone        string             `json:"timezone"`
	DurationMinutes int                `json:"durationMinutes"`
	Slots           []AvailableSlotDto `json:"slots"`
}
