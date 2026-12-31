package dto

type UpdateDoctorProfileDto struct {
	ProfessionalTitle     *string   `json:"professionalTitle" binding:"required,min=2,max=100"`
	Specializations       *[]string `json:"specializations" binding:"omitempty,min=1,dive,required,max=100"`
	PrimarySpecialization *string   `json:"primarySpecialization" binding:"omitempty,min=2,max=100"`
	Bio                   *string   `json:"bio" binding:"omitempty,max=1000"`
}
