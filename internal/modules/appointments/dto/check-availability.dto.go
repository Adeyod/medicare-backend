package dto

import "time"

type CheckAvailabilityDto struct {
	DoctorUserID    string    `json:"doctorUserId" binding:"omitempty"`
	ClinicServiceID string    `json:"clinicServiceId" binding:"omitempty"`
	StartAt         time.Time `json:"startAt" binding:"required"`
	DurationMinutes int       `json:"durationMinutes" binding:"required,min=15,max=240"`
}
