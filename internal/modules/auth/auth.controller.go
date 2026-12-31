package auth

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/Adeyod/medicare-backend/internal/middleware"
	"github.com/Adeyod/medicare-backend/internal/modules/auth/dto"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	"github.com/Adeyod/medicare-backend/pkg/response"
	"github.com/Adeyod/medicare-backend/pkg/validation"
	"github.com/gin-gonic/gin"
)

type AuthController struct {
	authService *AuthService
}

func NewAuthController(authService *AuthService) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

// Register godoc
// @Summary Register a user
// @Description Creates a new user account and initiates email verification
// @Tags Authentication
// @Accept json
// @Produce json
// @Security AppTypeAuth
// @Param request body dto.CreateUserDto true "User registration details"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /auth/register [post]
func (controller *AuthController) Register(c *gin.Context) {
	var payload dto.CreateUserDto

	if err := c.ShouldBindJSON(&payload); err != nil {
		message := validation.FormatValidationError(err)

		c.Error(apperrors.BadRequest(message))
		return
	}

	result, err := controller.authService.Register(c.Request.Context(), payload)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, response.Response{
		Success: true,
		Status:  201,
		Message: result,
	})
}

// VerifyEmail godoc
// @Summary Verify email address
// @Description Verifies a user's email address using the verification token.
// @Tags Authentication
// @Accept json
// @Produce json
// @Security AppTypeAuth
// @Param request body dto.VerifyEmailDto true "Email verification token"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /auth/verify-email [post]
func (controller *AuthController) VerifyEmail(c *gin.Context) {
	var payload dto.VerifyEmailDto

	err := c.ShouldBindJSON(&payload)

	if err != nil {
		message := validation.FormatValidationError(err)

		c.Error(apperrors.BadRequest(message))
		return
	}

	result, err := controller.authService.VerifyEmail(
		c.Request.Context(),
		payload.Token,
	)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Success: true,
		Status:  http.StatusOK,
		Message: result,
	})
}

// ResendEmailVerification godoc
// @Summary Resend email verification
// @Description Sends another email verification message to the supplied email address.
// @Tags Authentication
// @Accept json
// @Produce json
// @Security AppTypeAuth
// @Param request body dto.ForgotPasswordDto true "Email address"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /auth/resend-email-verification [post]
func (controller *AuthController) ResendEmailVerification(c *gin.Context) {
	var payload dto.ForgotPasswordDto

	err := c.ShouldBindJSON(&payload)

	if err != nil {
		message := validation.FormatValidationError(err)

		c.Error(apperrors.BadRequest(message))
		return
	}

	result, err := controller.authService.ResendEmailVerification(c.Request.Context(), payload)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, response.Response{
		Success: true,
		Status:  201,
		Message: result,
	})
}

// Login godoc
// @Summary Login user
// @Description Authenticates a user and returns authentication tokens and user information
// @Tags Authentication
// @Accept json
// @Produce json
// @Security AppTypeAuth
// @Param request body dto.LoginUserDto true "Login credentials"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /auth/login [post]
func (controller *AuthController) Login(c *gin.Context) {
	var payload dto.LoginUserDto

	err := c.ShouldBindJSON(&payload)

	if err != nil {
		message := validation.FormatValidationError(err)

		c.Error(apperrors.BadRequest(message))
		return
	}

	result, err := controller.authService.Login(c.Request.Context(), payload)

	if err != nil {
		c.Error(err)
		return
	}

	message := fmt.Sprintf("%s %s, login successfully.", result.User.FirstName, result.User.LastName)

	c.JSON(http.StatusOK, response.Response{
		Success: true,
		Status:  200,
		Message: message,
		Data:    result,
	})
}

// ForgotPassword godoc
// @Summary Request password reset
// @Description Initiates the password reset process by sending a reset token to the user's email
// @Tags Authentication
// @Accept json
// @Produce json
// @Security AppTypeAuth
// @Param request body dto.ForgotPasswordDto true "User email address"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /auth/forgot-password [post]
func (controller *AuthController) ForgotPassword(c *gin.Context) {
	var payload dto.ForgotPasswordDto

	err := c.ShouldBindJSON(&payload)

	if err != nil {
		message := validation.FormatValidationError(err)

		c.Error(apperrors.BadRequest(message))

		return
	}

	result, err := controller.authService.ForgotPassword(
		c.Request.Context(),
		payload,
	)

	if err != nil {
		c.Error(err)

		return
	}

	c.JSON(
		http.StatusOK,
		response.Response{
			Success: true,
			Status:  200,
			Message: result,
		})
}

// ResetPassword godoc
// @Summary Reset Password
// @Description Changes the user's password using a valid password reset token.
// @Tags Authentication
// @Accept json
// @Produce json
// @Security AppTypeAuth
// @Param request body dto.ResetPasswordDto true "Password reset details"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /auth/reset-password [post]
func (controller *AuthController) ResetPassword(c *gin.Context) {
	var payload dto.ResetPasswordDto

	err := c.ShouldBindJSON(&payload)

	if err != nil {
		message := validation.FormatValidationError(err)

		c.Error(apperrors.BadRequest(message))
		return
	}

	result, err := controller.authService.ResetPassword(
		c.Request.Context(),
		payload,
	)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Success: true,
		Status:  200,
		Message: result,
	})
}

// ResetAccessToken godoc
// @Summary Generate access token
// @Description Generates a new access token using a valid refresh token.
// @Tags Authentication
// @Produce json
// @Security RefreshTokenAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /auth/request-access-token [post]
func (controller *AuthController) RequestAccessToken(
	c *gin.Context,
) {
	user := middleware.GetCurrentUser(c)

	if user == nil {
		c.Error(apperrors.Unauthorized("Unauthorized"))
		return
	}

	accessToken, err := controller.authService.RequestAccessToken(c.Request.Context(), user)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Success: true,
		Status:  http.StatusOK,
		Message: "Access token generated successfully.",
		Data: map[string]string{
			"accessToken": accessToken,
		},
	})
}

// Logout godoc
// @Summary Logout user
// @description Logs out the authenticated user and invalidates the supplied access and refresh tokens.
// @Tags Authentication
// @Produce json
// @Security BearerAuth
// @Param x-refresh-token header string true "Refresh token"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /auth/logout [post]
func (controller *AuthController) Logout(
	c *gin.Context,
) {
	user := middleware.GetCurrentUser(c)

	if user == nil {
		c.Error(apperrors.Unauthorized(
			"Unauthorized.",
		))
		return
	}

	authorization := c.GetHeader("Authorization")

	if authorization == "" {
		c.Error(apperrors.Unauthorized(
			"Access token is required.",
		))

		return
	}

	parts := strings.SplitN(authorization, " ", 2)

	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		c.Error(apperrors.Unauthorized("Invalid authorization header."))
		return
	}

	accessToken := strings.TrimSpace(parts[1])

	if accessToken == "" {
		c.Error(apperrors.Unauthorized("Access token is required."))
		return
	}

	refreshToken := strings.TrimSpace(
		c.GetHeader("x-refresh-token"),
	)

	if refreshToken == "" {
		c.Error(apperrors.Unauthorized("Refresh token is required."))
		return
	}

	result, err := controller.authService.LogoutUser(
		c.Request.Context(),
		user,
		accessToken,
		refreshToken,
	)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Success: true,
		Status:  http.StatusOK,
		Message: result,
	})
}
