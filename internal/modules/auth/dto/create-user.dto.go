package dto

type CreateUserDto struct {
	FirstName       string `json:"firstName" binding:"required,min=2,max=50"`
	LastName        string `json:"lastName" binding:"required,min=2,max=50"`
	Email           string `json:"email" binding:"required,email" example:"ayodejiadebolu@gmail.com"`
	Phone           string `json:"phone" binding:"required,phonenumber"`
	Password        string `json:"password" binding:"required,min=8,max=32,strongpassword" example:"Kimora@123"`
	ConfirmPassword string `json:"confirmPassword" binding:"required,eqfield=Password"`
}
