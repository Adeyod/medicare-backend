package validation

import (
	"unicode"

	"github.com/go-playground/validator/v10"
)

func StrongPassword(field validator.FieldLevel) bool {
	password := field.Field().String()

	var hasUpper bool
	var hasLower bool
	var hasNumber bool
	var hasSpecial bool

	for _, character := range password {
		switch {
		case unicode.IsUpper(character):
			hasUpper = true

		case unicode.IsLower(character):
			hasLower = true

		case unicode.IsNumber(character):
			hasNumber = true

		case !unicode.IsLetter(character) &&
			!unicode.IsNumber(character) &&
			!unicode.IsSpace(character):
			hasSpecial = true
		}
	}

	return hasLower && hasUpper && hasNumber && hasSpecial
}
