package dto

import (
	"github.com/Adeyod/medicare-backend/internal/modules/clinics/schema"
)

type CreateClinicDto struct {
	Name                      string                   `json:"name" binding:"required,min=2,max=120,notblank"`
	BusinessType              schema.BusinessType      `json:"businessType" binding:"required,oneof=CLINIC DENTAL SPA HOSPITAL WELLNESS OTHER"`
	Timezone                  string                   `json:"timezone" binding:"required,notblank"`
	DefaultAppointmentType    schema.AppointmentType   `json:"defaultAppointmentType" binding:"required,oneof=IN_PERSON ONLINE"`
	SupportedAppointmentTypes []schema.AppointmentType `json:"supportedAppointmentTypes" binding:"required,min=1,dive,oneof=IN_PERSON ONLINE"`
	BookingSettings           *schema.BookingSettings  `json:"bookingSettings" binding:"required"`
}
