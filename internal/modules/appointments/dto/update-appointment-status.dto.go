package dto

import "github.com/Adeyod/medicare-backend/internal/modules/appointments/schema"

type UpdateAppointmentStatusDto struct {
	Status schema.AppointmentStatus `json:"status" binding:"required"`
	Reason string                   `json:"reason" binding:"omitempty,max=500"`
}
