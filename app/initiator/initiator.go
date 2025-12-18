package initiator

import (
	handlerApiKey "cheche-sms-api/handler/apikey"
	"cheche-sms-api/handler/middleware"
	"cheche-sms-api/modules/apikey"
	repository "cheche-sms-api/repository/apikey"
	routeApiKey "cheche-sms-api/route/api-key"

	// Message Module Imports
	handlerMessage "cheche-sms-api/handler/meesage" // Typo in package name
	"cheche-sms-api/modules/message"
	"cheche-sms-api/modules/smpp"
	repoMessage "cheche-sms-api/repository/message"
	routeMessage "cheche-sms-api/route/message"
	"cheche-sms-api/utils"

	// Billing
	handlerBilling "cheche-sms-api/handler/billing"
	"cheche-sms-api/modules/billing"
	repoBilling "cheche-sms-api/repository/billing"
	routeBilling "cheche-sms-api/route/billing"

	// customer pricing
	handlercustomerPricing "cheche-sms-api/handler/customerpricing"
	"cheche-sms-api/modules/customerpricing"
	repoCustomerPricing "cheche-sms-api/repository/customer_pricing"
	routeCustomerPricing "cheche-sms-api/route/customerpricing"

	// Webhooks
	handlerWebhook "cheche-sms-api/handler/webhook"
	"cheche-sms-api/modules/webhook"
	repoWebhook "cheche-sms-api/repository/webhook"
	routeWebhook "cheche-sms-api/route/webhook"

	"cheche-sms-api/modules/tenant"

	handlerAuth "cheche-sms-api/handler/auth"
	handlerRegistration "cheche-sms-api/handler/tenant"
	"cheche-sms-api/modules/auth"
	repoRegistration "cheche-sms-api/repository/tenant"
	routeAuth "cheche-sms-api/route/auth"
	routeRegistration "cheche-sms-api/route/tenant"

	"github.com/gin-gonic/gin"
)

type ApiKeyModule struct {
	AuthMiddleware middleware.AuthMiddleware
	cfg            *utils.Config
}

func InitApiKey(router *gin.RouterGroup) *ApiKeyModule {

	apiKeyRepo := repository.NewApiKeyRepository()

	apiKeyService := apikey.NewService(apiKeyRepo)

	apiKeyHandler := handlerApiKey.NewApiKeyHandler(apiKeyService)

	authMiddleware := middleware.InitAuthMiddleware(apiKeyService)

	routeApiKey.InitRoute(router, apiKeyHandler, authMiddleware)

	return &ApiKeyModule{
		AuthMiddleware: authMiddleware,
	}
}

func InitBilling(router *gin.RouterGroup, authMiddleware middleware.AuthMiddleware) {
	billingRepo := repoBilling.NewBillingRepository()
	billingService := billing.NewService(billingRepo)
	billingHandler := handlerBilling.NewHandler(billingService)
	routeBilling.InitRoute(router, billingHandler, authMiddleware)
}

func InitMessage(router *gin.RouterGroup, authMiddleware middleware.AuthMiddleware, smppService *smpp.SMPPService, cfg *utils.Config) {
	messageRepo := repoMessage.NewMessageRepository()
	billingRepo := repoBilling.NewBillingRepository()
	customerPricingRepo := repoCustomerPricing.NewBillingRepository()
	messageService := message.NewService(messageRepo, customerPricingRepo, billingRepo, smppService, cfg)

	messageHandler := handlerMessage.NewMessageHandler(messageService)

	routeMessage.InitRoute(router, messageHandler, authMiddleware)
}

func InitCustomerPricing(router *gin.RouterGroup, authMiddleware middleware.AuthMiddleware) {
	customerPricingRepo := repoCustomerPricing.NewBillingRepository()
	billingRepo := repoBilling.NewBillingRepository()
	customerPricingService := customerpricing.NewService(customerPricingRepo, billingRepo)
	customerPricingHandler := handlercustomerPricing.NewHandler(customerPricingService)
	routeCustomerPricing.InitRoute(router, customerPricingHandler, authMiddleware)

}

func InitWebhook(router *gin.RouterGroup, authMiddleware middleware.AuthMiddleware) {
	webhookRepo := repoWebhook.NewWebhookRepository()
	webhookService := webhook.NewService(webhookRepo)
	webhookHandler := handlerWebhook.NewHandler(webhookService)
	routeWebhook.InitRoute(router, webhookHandler, authMiddleware)
}

func InitTenant(router *gin.RouterGroup, cfg *utils.Config) {
	tenantRepo := repoRegistration.NewTenantRepository()
	authSvc := auth.NewService(cfg, tenantRepo)
	tenantService := tenant.NewService(tenantRepo, authSvc)
	tenantHandler := handlerRegistration.NewHandler(tenantService)
	routeRegistration.RegisterRoutes(router, tenantHandler)
}

func InitAuth(router *gin.RouterGroup, cfg *utils.Config) {
	tenantRepo := repoRegistration.NewTenantRepository()
	authModule := auth.NewService(cfg, tenantRepo)

	authHandler := handlerAuth.NewHandler(authModule)
	routeAuth.RegisterRoutes(router, authHandler)
}

// InitApp initializes all application modules.
func InitApp(router *gin.RouterGroup, smppService *smpp.SMPPService, cfg *utils.Config) {

	apiKeyModule := InitApiKey(router)

	InitMessage(router, apiKeyModule.AuthMiddleware, smppService, cfg)
	InitBilling(router, apiKeyModule.AuthMiddleware)
	InitCustomerPricing(router, apiKeyModule.AuthMiddleware)
	InitWebhook(router, apiKeyModule.AuthMiddleware)

	InitAuth(router, cfg)
	InitTenant(router, cfg)

}
