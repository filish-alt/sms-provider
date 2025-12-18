package billing

import (
	"cheche-sms-api/handler"
	"cheche-sms-api/handler/middleware"
	"cheche-sms-api/route"
	"net/http"

	"github.com/gin-gonic/gin"
)

func InitRoute(api *gin.RouterGroup, billingHandler handler.Billing, authMiddleware middleware.AuthMiddleware) {
	billingGroup := api.Group("/pricing-tier")

	billingRoutes := []route.Router{
		{
			Method:  http.MethodPost,
			Handler: billingHandler.CreatePricingTier,
			Path:    "",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
			},
		},

		{
			Method:  http.MethodGet,
			Handler: billingHandler.GetByPricingTierID,
			Path:    ":id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
			},
		},

		{
			Method:  http.MethodGet,
			Handler: billingHandler.ListPackages,
			Path:    "",

		},

		{
			Method:  http.MethodPut,
			Handler: billingHandler.UpdatePricingTier,
			Path:    ":id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
			},
			
		},
		{
			Method:  http.MethodDelete,
			Handler: billingHandler.DeletePricingTier,
			Path:    ":id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
			},
		},
	}
	route.RegisterRoute(billingGroup, billingRoutes)
}
