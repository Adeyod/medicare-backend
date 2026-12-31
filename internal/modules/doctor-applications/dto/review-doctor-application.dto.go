package dto

type ReviewDoctorApplicationDto struct {
	Status          string `json:"status" binding:"required,oneof=UNDER_REVIEW APPROVED REJECTED"`
	ReviewNote      string `json:"reviewNote" binding:"omitempty,max=1000"`
	RejectionReason string `json:"rejectionReason" binding:"omitempty,max=1000"`
}
