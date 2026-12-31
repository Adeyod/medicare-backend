package dto

import "github.com/Adeyod/medicare-backend/internal/modules/users/schema"

type CreateUserDto struct {
	FirstName string
	LastName  string
	Email     string
	Password  string
	Phone     string
	Role      schema.Role
}
