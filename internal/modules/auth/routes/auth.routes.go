package routes

import (
	"github.com/Adeyod/medicare-backend/internal/middleware"
	"github.com/Adeyod/medicare-backend/internal/modules/auth"
	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(
	router *gin.RouterGroup,
	controller *auth.AuthController,
	jwtMiddleware *middleware.JwtMiddleware,
	refreshTokenMiddleware *middleware.RefreshTokenMiddleware,
) {
	authRoutes := router.Group("/auth")

	authRoutes.POST("/login", controller.Login)
	authRoutes.POST("/register", controller.Register)
	authRoutes.POST("/verify-email", controller.VerifyEmail)
	authRoutes.POST("/resend-email-verification", controller.ResendEmailVerification)
	authRoutes.POST("/forgot-password", controller.ForgotPassword)
	authRoutes.POST("/reset-password", controller.ResetPassword)

	protectedRoutes := authRoutes.Group("")
	protectedRoutes.Use(jwtMiddleware.Handle())

	protectedRoutes.POST("/logout", controller.Logout)

	refreshTokenRoute := authRoutes.Group("")
	refreshTokenRoute.Use(refreshTokenMiddleware.Handle())

	refreshTokenRoute.POST("/request-access-token", controller.RequestAccessToken)

}
