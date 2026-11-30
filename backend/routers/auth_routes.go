package routers

import (
	"github.com/gin-gonic/gin"

	authHandler "aipath/backend/internal/auth/handler"
)

func registerAuthRoutes(api *gin.RouterGroup, handler *authHandler.AuthHandler) {
	if handler == nil {
		return
	}

	api.GET("/auth/csrf", handler.CSRF)
	auth := api.Group("/auth", handler.RequireCSRF())
	auth.POST("/register", handler.Register)
	auth.POST("/verify-email", handler.VerifyEmail)
	auth.POST("/resend-verification", handler.ResendVerification)
	auth.POST("/forgot-password", handler.ForgotPassword)
	auth.POST("/reset-password", handler.ResetPassword)
	auth.POST("/login", handler.Login)
	auth.POST("/firebase", handler.FirebaseGoogle)
	auth.POST("/refresh", handler.Refresh)
	auth.POST("/logout", handler.Logout)
	auth.POST("/reauth", handler.Reauthenticate)
	api.GET("/me", handler.Profile)
	api.PATCH("/me", handler.RequireCSRF(), handler.UpdateProfile)
	api.DELETE("/me", handler.RequireCSRF(), handler.DeleteAccount)
}
