package dto

import "time"

type RescheduleAppointmentDto struct {
	StartAt         time.Time `json:"startAt" binding:"required"`
	DurationMinutes int       `json:"durationMinutes" binding:"required,min=15,max=240"`
}
