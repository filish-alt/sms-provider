package auth

import (
	authHandler "cheche-sms-api/handler/auth"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, h *authHandler.Handler) {
	g := router.Group("/auth")
	{
		g.POST("/otp/send", h.SendOTP)
		g.POST("/otp/verify", h.VerifyOTP)
		g.POST("/signin", h.Login)
	}
}
