package dto

type CreateDoctorProfileDto struct {
	ProfessionalTitle     string   `json:"professionalTitle" binding:"required,min=2,max=100"`
	Specializations       []string `json:"specializations" binding:"required,min=1,dive,required,max=100"`
	PrimarySpecialization string   `json:"primarySpecialization" binding:"required,min=2,max=100"`
	Bio                   string   `json:"bio" binding:"omitempty,max=1000"`
}
