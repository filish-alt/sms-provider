package apikey

import (
	"cheche-sms-api/handler"
	"cheche-sms-api/handler/middleware"

	"cheche-sms-api/route"
	"net/http"

	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	handler handler.ApiKey,
	authMiddleware middleware.AuthMiddleware) {

	apikeyRoutes := []route.Router{
		{
			Method:  http.MethodPost,
			Handler: handler.Create,
			Path:    "api-keys",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
			},
		},

		{
			Method:  http.MethodGet,
			Handler: handler.List,
			Path:    "api-keys",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
			},
		},
		{
			Method:  http.MethodDelete,
			Handler: handler.Revoke,
			Path:    "api-keys/:id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
			},
		},
	}

	route.RegisterRoute(grp, apikeyRoutes)
}
