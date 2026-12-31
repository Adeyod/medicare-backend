package dto

import (
	"time"

	clinicschema "github.com/Adeyod/medicare-backend/internal/modules/clinics/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type AccessibleClinicDto struct {
	ID                        bson.ObjectID                  `json:"id"`
	Name                      string                         `json:"name"`
	Slug                      string                         `json:"slug"`
	BusinessType              clinicschema.BusinessType      `json:"businessType"`
	Timezone                  string                         `json:"timezone"`
	DefaultAppointmentType    clinicschema.AppointmentType   `json:"defaultAppointmentType"`
	SupportedAppointmentTypes []clinicschema.AppointmentType `json:"supportedAppointmentTypes"`
	Status                    clinicschema.ClinicStatus      `json:"status"`
	Role                      string                         `json:"role"`
	CreatedAt                 time.Time                      `json:"createdAt"`
	UpdatedAt                 time.Time                      `json:"updatedAt"`
}

type AccessibleClinicsResponse struct {
	Clinics []AccessibleClinicDto `json:"clinics"`
}
