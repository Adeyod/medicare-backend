package middleware

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	appvalidation "github.com/Adeyod/medicare-backend/pkg/validation"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func ErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		if c.Writer.Written() {
			return
		}

		err := c.Errors.Last().Err

		statusCode := http.StatusInternalServerError
		message := "Internal server error"
		errorCode := "INTERNAL_SERVER_ERROR"

		var appError *apperrors.AppError

		if errors.As(err, &appError) {
			statusCode = appError.StatusCode
			message = appError.Message
			errorCode = appError.Code
		} else {
			var validationErrors validator.ValidationErrors

			if errors.As(err, &validationErrors) {
				statusCode = http.StatusBadRequest
				message = appvalidation.FormatValidationError(err)
				errorCode = "VALIDATION_ERROR"
			} else {
				var syntaxError *json.SyntaxError
				var typeError *json.UnmarshalTypeError

				if errors.As(err, &syntaxError) ||
					errors.As(err, &typeError) ||
					errors.Is(err, io.EOF) {
					statusCode = http.StatusBadRequest
					message = "Invalid request body."
					errorCode = "BAD_REQUEST"
				}
			}
		}

		c.JSON(statusCode, gin.H{
			"success":    false,
			"message":    message,
			"error":      errorCode,
			"statusCode": statusCode,
		})
	}
}
