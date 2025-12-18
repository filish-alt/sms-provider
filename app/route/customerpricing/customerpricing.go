package customerpricing

import (
	"cheche-sms-api/handler"
	"cheche-sms-api/handler/middleware"
	"cheche-sms-api/route"
	"net/http"

	"github.com/gin-gonic/gin"
)

func InitRoute(api *gin.RouterGroup, customerPricingHandler handler.CustomerPricing, authMiddleware middleware.AuthMiddleware) {
	customerPricingGroup := api.Group("/customer-pricing")

	customerPricingRoutes := []route.Router{
		{
			Method:  http.MethodPost,
			Handler: customerPricingHandler.CreateCustomerPricing,
			Path:    "tenant/:tenantId",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
			},
		},

		{
			Method:  http.MethodGet,
			Handler: customerPricingHandler.GetCustomerPricingByID,
			Path:    ":id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
			},
		},

		{
			Method:  http.MethodGet,
			Handler: customerPricingHandler.ListCustomerPricing,
			Path:    "",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
			},
		},

		{
			Method:  http.MethodPut,
			Handler: customerPricingHandler.UpdateCustomerPricing,
			Path:    ":id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthrizationMiddleware(),
			},
		},

	}
	route.RegisterRoute(customerPricingGroup,customerPricingRoutes)
}
