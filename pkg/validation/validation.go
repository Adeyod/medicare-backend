// package validation

// import (
// 	"errors"
// 	"fmt"
// 	"reflect"
// 	"strings"
// 	"unicode"

// 	"github.com/gin-gonic/gin/binding"
// 	"github.com/go-playground/validator/v10"
// )

// func RegisterCustomValidations(validate *validator.Validate) error {
// 	err := validate.RegisterValidation("strongpassword", StrongPassword)

// 	if err != nil {
// 		return err
// 	}

// 	err = validate.RegisterValidation("notblank", NotBlank)

// 	if err != nil {
// 		return err
// 	}

// 	err = validate.RegisterValidation("phonenumber", PhoneNumber)

// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }

// func RegisterValidations() error {
// 	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
// 		return RegisterCustomValidations(v)
// 	}

// 	return nil
// }

// func FormatValidationError(err error) string {
// 	var validationErrors validator.ValidationErrors

// 	if !errors.As(err, &validationErrors) {
// 		return "Invalid request"
// 	}

// 	fieldError := validationErrors[0]
// 	field := formatFieldName(fieldError.Field())

// 	switch fieldError.Tag() {
// 	case "required":
// 		return fmt.Sprintf("%s is required.", field)

// 	case "email":
// 		return fmt.Sprintf("%s must be a valid email address", field)

// 	case "strongpassword":
// 		return "Password must contain at least one uppercase letter, one lowercase letter, one number and one special character"

// 	case "phonenumber":
// 		return "Invalid phone number"

// 	case "min":
// 		return formatLimitMessage(field, fieldError, "at least")

// 	case "max":
// 		return formatLimitMessage(field, fieldError, "at most")

// 	case "len":
// 		return fmt.Sprintf("%s must contain exactly %s items or characters", field, fieldError.Param())

// 	case "oneof":
// 		return fmt.Sprintf("%s must be one of the following %s.", field, fieldError.Param())

// 	case "notblank":
// 		return fmt.Sprintf("%s cannot be empty.", field)

// 	case "eqfield":
// 		return fmt.Sprintf("%s must match %s.", field, fieldError.Param())

// 	case "gt":
// 		return fmt.Sprintf("%s must be greater than %s.", field, fieldError.Param())

// 	case "gte":
// 		return fmt.Sprintf("%s must be at least %s.", field, fieldError.Param())

// 	case "lt":
// 		return fmt.Sprintf("%s must be less than %s", field, fieldError.Param())

// 	case "lte":
// 		return fmt.Sprintf("%s must not exceed %s.", field, fieldError.Param())

// 	case "url":
// 		return fmt.Sprintf("%s must be a valid URL.", field)

// 	case "uuid":
// 		return fmt.Sprintf("%s must be a valid UUID.", field)

// 	case "required_if":
// 		return fmt.Sprintf("%s is required.", field)

// 	default:
// 		return "Invalid value for " + field + "."

// 	}
// }

// func formatLimitMessage(
// 	field string,
// 	fieldError validator.FieldError,
// 	limit string,
// ) string {
// 	kind := fieldError.Kind()

// 	switch kind {
// 	case reflect.Slice, reflect.Array, reflect.Map:
// 		return fmt.Sprintf(
// 			"%s must contain %s %s items.",
// 			field,
// 			limit,
// 			fieldError.Param(),
// 		)

// 	case reflect.String:
// 		return fmt.Sprintf(
// 			"%s must contain %s %s characters.",
// 			field,
// 			limit,
// 			fieldError.Param(),
// 		)

// 	default:
// 		return fmt.Sprintf(
// 			"%s must be %s %s.",
// 			field,
// 			limit,
// 			fieldError.Param(),
// 		)

// 	}
// }

// func formatFieldName(field string) string {
// 	var result strings.Builder

// 	for i, character := range field {
// 		if i > 0 && unicode.IsUpper(character) {
// 			result.WriteRune(' ')
// 		}

// 		if i == 0 {
// 			result.WriteRune(unicode.ToUpper(character))
// 		} else {
// 			result.WriteRune(character)
// 		}

// 	}

// 	return result.String()
// }

package validation

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func RegisterCustomValidations(validate *validator.Validate) error {
	if err := validate.RegisterValidation("strongpassword", StrongPassword); err != nil {
		return err
	}

	if err := validate.RegisterValidation("notblank", NotBlank); err != nil {
		return err
	}

	if err := validate.RegisterValidation("phonenumber", PhoneNumber); err != nil {
		return err
	}

	return nil
}

func RegisterValidations() error {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		return RegisterCustomValidations(v)
	}

	return nil
}

func FormatValidationError(err error) string {
	if err == nil {
		return "Invalid request."
	}

	// Handle struct validation errors.
	var validationErrors validator.ValidationErrors

	if errors.As(err, &validationErrors) {
		messages := make([]string, 0, len(validationErrors))

		for _, fieldError := range validationErrors {
			field := formatFieldName(fieldError.Field())
			messages = append(messages, formatSingleValidationError(field, fieldError))
		}

		return strings.Join(messages, "; ")
	}

	// Handle JSON field type errors.
	var typeError *json.UnmarshalTypeError

	if errors.As(err, &typeError) {
		field := typeError.Field

		if field == "" {
			field = "Request body"
		}

		return fmt.Sprintf(
			"%s must be %s, but received %s.",
			formatJSONFieldName(field),
			typeError.Type.String(),
			typeError.Value,
		)
	}

	// Handle malformed JSON.
	var syntaxError *json.SyntaxError

	if errors.As(err, &syntaxError) {
		return fmt.Sprintf(
			"Malformed JSON request body at position %d.",
			syntaxError.Offset,
		)
	}

	// Handle empty request bodies.
	if errors.Is(err, io.EOF) {
		return "Request body cannot be empty."
	}

	// Handle JSON data that cannot be decoded.
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return "Request body contains incomplete JSON."
	}

	return "Invalid request body. Please check your JSON format and field values."
}

func formatSingleValidationError(
	field string,
	fieldError validator.FieldError,
) string {
	switch fieldError.Tag() {
	case "required":
		return fmt.Sprintf("%s is required.", field)

	case "email":
		return fmt.Sprintf("%s must be a valid email address.", field)

	case "strongpassword":
		return "Password must contain at least one uppercase letter, one lowercase letter, one number and one special character."

	case "phonenumber":
		return "Invalid phone number."

	case "min":
		return formatLimitMessage(field, fieldError, "at least")

	case "max":
		return formatLimitMessage(field, fieldError, "at most")

	case "len":
		return fmt.Sprintf(
			"%s must contain exactly %s items or characters.",
			field,
			fieldError.Param(),
		)

	case "oneof":
		return fmt.Sprintf(
			"%s must be one of the following: %s.",
			field,
			fieldError.Param(),
		)

	case "notblank":
		return fmt.Sprintf("%s cannot be empty.", field)

	case "eqfield":
		return fmt.Sprintf(
			"%s must match %s.",
			field,
			fieldError.Param(),
		)

	case "gt":
		return fmt.Sprintf("%s must be greater than %s.", field, fieldError.Param())

	case "gte":
		return fmt.Sprintf("%s must be at least %s.", field, fieldError.Param())

	case "lt":
		return fmt.Sprintf("%s must be less than %s.", field, fieldError.Param())

	case "lte":
		return fmt.Sprintf("%s must not exceed %s.", field, fieldError.Param())

	case "url":
		return fmt.Sprintf("%s must be a valid URL.", field)

	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID.", field)

	case "required_if":
		return fmt.Sprintf("%s is required.", field)

	default:
		return fmt.Sprintf("Invalid value for %s.", field)
	}
}

func formatLimitMessage(
	field string,
	fieldError validator.FieldError,
	limit string,
) string {
	kind := fieldError.Kind()

	switch kind {
	case reflect.Slice, reflect.Array, reflect.Map:
		return fmt.Sprintf(
			"%s must contain %s %s items.",
			field,
			limit,
			fieldError.Param(),
		)

	case reflect.String:
		return fmt.Sprintf(
			"%s must contain %s %s characters.",
			field,
			limit,
			fieldError.Param(),
		)

	default:
		return fmt.Sprintf(
			"%s must be %s %s.",
			field,
			limit,
			fieldError.Param(),
		)
	}
}

func formatFieldName(field string) string {
	var result strings.Builder

	for i, character := range field {
		if i > 0 && unicode.IsUpper(character) {
			result.WriteRune(' ')
		}

		if i == 0 {
			result.WriteRune(unicode.ToUpper(character))
		} else {
			result.WriteRune(character)
		}
	}

	return result.String()
}

func formatJSONFieldName(field string) string {
	parts := strings.Split(field, ".")

	for i, part := range parts {
		parts[i] = formatFieldName(part)
	}

	return strings.Join(parts, " ")
}
