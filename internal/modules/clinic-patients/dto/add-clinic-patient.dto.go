package dto

type AddClinicPatientDto struct {
	UserID string `json:"userId" binding:"required"`
}

type CreateGuestClinicPatientDto struct {
	FirstName string `json:"firstName" binding:"required,min=2,max=100"`
	LastName  string `json:"lastName" binding:"required,min=2,max=100"`
	Phone     string `json:"phone" binding:"required,min=2,max=100"`
	Email     string `json:"email" binding:"required,min=2,max=100"`
}
