package dto

type VerifyEmailDto struct {
	Token string `json:"token" binding:"required"`
}
