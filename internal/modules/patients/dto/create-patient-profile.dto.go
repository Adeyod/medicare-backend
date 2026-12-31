package dto

import (
	"time"

	"github.com/Adeyod/medicare-backend/internal/modules/patients/schema"
)

type CreatePatientProfileDto struct {
	DateOfBirth      *time.Time               `json:"dateOfBirth" binding:"omitempty"`
	Gender           schema.PatientGender     `json:"gender" binding:"omitempty,oneof=MALE FEMALE OTHER"`
	Address          *schema.PatientAddress   `json:"address" binding:"omitempty"`
	EmergencyContact *schema.EmergencyContact `json:"emergencyContact" binding:"omitempty"`
}
