package tenant

import (
	"cheche-sms-api/handler"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, h handler.Tenant) {
	api := router.Group("/api/v1")
	{
		api.POST("/register", h.RegisterCompany)
	}
}
