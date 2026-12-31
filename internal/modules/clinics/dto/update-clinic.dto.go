package dto

import (
	"github.com/Adeyod/medicare-backend/internal/modules/clinics/schema"
)

type UpdateClinicDto struct {
	Name                      *string                   `json:"name" binding:"omitempty,min=2,max=120,notblank"`
	BusinessType              *schema.BusinessType      `json:"businessType" binding:"omitempty,oneof=CLINIC DENTAL SPA HOSPITAL WELLNESS OTHER"`
	Timezone                  *string                   `json:"timezone" binding:"omitempty,notblank"`
	DefaultAppointmentType    *schema.AppointmentType   `json:"defaultAppointmentType" binding:"omitempty,oneof=IN_PERSON ONLINE"`
	SupportedAppointmentTypes *[]schema.AppointmentType `json:"supportedAppointmentTypes" binding:"omitempty,min=1,dive,oneof=IN_PERSON ONLINE"`
	BookingSettings           *schema.BookingSettings   `json:"bookingSettings"`
}
