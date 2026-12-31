package dto

import "time"

type CreateAppointmentDto struct {
	ClinicServiceID string `json:"clinicServiceId" binding:"omitempty"`

	ClinicPatientID string `json:"clinicPatientId" binding:"omitempty"`
	DoctorUserID    string `json:"doctorUserId" binding:"omitempty"`

	FirstName string `json:"firstName" binding:"required_without=ClinicPatientID,min=2,max=100"`
	LastName  string `json:"lastName" binding:"required_without=ClinicPatientID,min=2,max=100"`
	Phone     string `json:"phone" binding:"required_without=ClinicPatientID,min=7,max=30"`
	Email     string `json:"email" binding:"omitempty,email,max=150"`

	AppointmentType string `json:"appointmentType" binding:"required,oneof=IN_PERSON ONLINE"`

	Title       string `json:"title" binding:"omitempty,min=2,max=150"`
	Description string `json:"description" binding:"omitempty,max=2000"`

	StartAt         time.Time `json:"startAt" binding:"required"`
	DurationMinutes int       `json:"durationMinutes" binding:"omitempty,min=15,max=240"`
}
