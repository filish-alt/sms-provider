package route

import (
	"cheche-sms-api/handler"
	"cheche-sms-api/handler/middleware"
	"cheche-sms-api/route"
	"net/http"

	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	handler handler.Message,
	authMiddleware middleware.AuthMiddleware) {

	messageGroup := grp.Group("/message")

	messageRoutes := []route.Router{
		{
			Method:  http.MethodPost,
			Handler: handler.SendMessage,
			Path:    "/send",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
				authMiddleware.ApiKeyAuth(),
			},
		},
		{
			Method:  http.MethodPost,
			Handler: handler.SendBulkMessages,
			Path:    "/send-bulk",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
				authMiddleware.ApiKeyAuth(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.ListMessages,
			Path:    "",
				Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetMessage,
			Path:    "/:id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
			},
		},
	
		{
			Method:  http.MethodGet,
			Handler: handler.GetMessageStatus,
			Path:    "/:id/status",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
			},
		
		},
	}
	route.RegisterRoute(messageGroup, messageRoutes)
}
