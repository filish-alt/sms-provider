package initiator

import (
	handlerApiKey "cheche-sms-api/handler/apikey"
	handlerAuth "cheche-sms-api/handler/auth"
	"cheche-sms-api/handler/middleware"
	handlerRegistration "cheche-sms-api/handler/tenant"
	"cheche-sms-api/modules/apikey"
	repository "cheche-sms-api/repository/apikey"
	routeApiKey "cheche-sms-api/route/api-key"

	// Message Module Imports
	handlerMessage "cheche-sms-api/handler/meesage" // Typo in package name
	"cheche-sms-api/modules/auth"
	"cheche-sms-api/modules/message"
	"cheche-sms-api/modules/smpp"
	"cheche-sms-api/modules/tenant"
	repoMessage "cheche-sms-api/repository/message"
	repoRegistration "cheche-sms-api/repository/tenant"
	routeAuth "cheche-sms-api/route/auth"
	routeMessage "cheche-sms-api/route/message"
	routeRegistration "cheche-sms-api/route/tenant"
	"cheche-sms-api/utils"

	"github.com/gin-gonic/gin"
)

type ApiKeyModule struct {
	AuthMiddleware middleware.AuthMiddleware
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

func InitMessage(router *gin.RouterGroup, authMiddleware middleware.AuthMiddleware, smppService *smpp.SMPPService, cfg *utils.Config) {
	messageRepo := repoMessage.NewMessageRepository()

	messageService := message.NewService(messageRepo, smppService, cfg)

	messageHandler := handlerMessage.NewMessageHandler(messageService)

	routeMessage.InitRoute(router, messageHandler, authMiddleware)
}

func InitTenant(router *gin.Engine, authSvc *auth.Service) {
	tenantRepo := repoRegistration.NewTenantRepository()
	tenantService := tenant.NewService(tenantRepo, authSvc)
	tenantHandler := handlerRegistration.NewHandler(tenantService)
	routeRegistration.RegisterRoutes(router, tenantHandler)
}

func InitAuth(router *gin.Engine, authSvc *auth.Service) {
	authHandler := handlerAuth.NewHandler(authSvc)
	routeAuth.RegisterRoutes(router, authHandler)
}

// InitApp initializes all application modules.
func InitApp(router *gin.Engine, smppService *smpp.SMPPService, cfg *utils.Config) {
	// Initialize Tenant Repository first
	tenantRepo := repoRegistration.NewTenantRepository()

	// Initialize Shared Auth Service with Repo
	authSvc := auth.NewService(cfg, tenantRepo)

	// API Group for authorized routes
	apiGroup := router.Group("")

	apiKeyModule := InitApiKey(apiGroup)
	InitMessage(apiGroup, apiKeyModule.AuthMiddleware, smppService, cfg)

	// Tenant Routes (typically public)
	// Re-use authSvc and create dedicated tenant modules
	tenantService := tenant.NewService(tenantRepo, authSvc)
	tenantHandler := handlerRegistration.NewHandler(tenantService)
	routeRegistration.RegisterRoutes(router, tenantHandler)

	// Auth Routes
	InitAuth(router, authSvc)
}
