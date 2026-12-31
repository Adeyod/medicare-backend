package dto

type ResetPasswordDto struct {
	Password        string `json:"password" binding:"required,min=8,max=32,strongpassword" example:"Kimora@123"`
	ConfirmPassword string `json:"confirmPassword" binding:"required,eqfield=Password"`
	Token           string `json:"token" binding:"required"`
}
