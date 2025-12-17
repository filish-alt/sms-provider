package webhook

import (
	handler "cheche-sms-api/handler/webhook"
	"cheche-sms-api/handler/middleware"

	"github.com/gin-gonic/gin"
)

// InitRoute initializes the webhook routes
func InitRoute(router *gin.RouterGroup, handler *handler.Handler, authMiddleware middleware.AuthMiddleware) {
	webhooks := router.Group("/webhooks")
	webhooks.Use(authMiddleware.ApiKeyAuth())
	{
		webhooks.POST("", handler.CreateWebhook)
		webhooks.GET("", handler.ListWebhooks)
		webhooks.GET("/:id", handler.GetWebhook)
		webhooks.PUT("/:id", handler.UpdateWebhook)
		webhooks.DELETE("/:id", handler.DeleteWebhook)
	}
}

