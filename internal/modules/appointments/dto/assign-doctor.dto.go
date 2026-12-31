package dto

type AssignDoctorDto struct {
	DoctorUserID string `json:"doctorUserId" binding:"required"`
}
