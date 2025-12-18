package tenant

import (
	"cheche-sms-api/handler"
	"cheche-sms-api/route"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, h handler.Tenant) {
	//api := router.Group("")
	registerRoutes :=[]route.Router{
	{
		Method: http.MethodPost,
		Handler: h.RegisterCompany,
		Path: "/register",
	},
}

route.RegisterRoute(router, registerRoutes)
}
