package validation

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var nigerianPhoneRegex = regexp.MustCompile(
	`^(?:0[789][01]\d{8}|\+234[789][01]\d{8})$`,
)

func PhoneNumber(field validator.FieldLevel) bool {
	phone := field.Field().String()

	return nigerianPhoneRegex.MatchString(phone)
}
