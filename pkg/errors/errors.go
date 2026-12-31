package errors

import "fmt"

type AppError struct {
	Message    string
	StatusCode int
	Code       string
}

func (appError *AppError) Error() string {
	return appError.Message

}

func New(
	message string,
	statusCode int,
	code string,
) *AppError {
	return &AppError{
		Message:    message,
		StatusCode: statusCode,
		Code:       code,
	}
}

func BadRequest(message string) *AppError {
	return New(message, 400, "BAD_REQUEST")
}

func Unauthorized(message string) *AppError {
	return New(
		message, 401, "UNAUTHORIZED",
	)
}

func Forbidden(message string) *AppError {
	return New(message, 403, "FORBIDDEN")
}

func NotFound(message string) *AppError {
	return New(
		message, 404,
		"NOT_FOUND",
	)
}

func Conflict(message string) *AppError {
	return New(message, 409, "CONFLICT")
}

func Internal(message string) *AppError {
	return New(message, 500, "INTERNAL_SERVER_ERROR")
}

func FormatError(err error) string {
	if err == nil {
		return ""
	}

	return fmt.Sprintf("%v", err)
}

func IsNotFound(err error) bool {
	if err == nil {
		return false
	}

	appError, ok := err.(*AppError)

	if !ok {
		return false
	}

	return appError.Code == "NOT_FOUND"
}
