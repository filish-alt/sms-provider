package initiator

import (
	handlerApiKey "cheche-sms-api/handler/apikey"
	handlerAuth "cheche-sms-api/handler/auth"
	"cheche-sms-api/handler/middleware"
	handlerRegistration "cheche-sms-api/handler/registration"
	"cheche-sms-api/modules/apikey"
	repository "cheche-sms-api/repository/apikey"
	routeApiKey "cheche-sms-api/route/api-key"

	// Message Module Imports
	handlerMessage "cheche-sms-api/handler/meesage" // Typo in package name
	"cheche-sms-api/modules/auth"
	"cheche-sms-api/modules/message"
	"cheche-sms-api/modules/registration"
	"cheche-sms-api/modules/smpp"
	repoMessage "cheche-sms-api/repository/message"
	repoRegistration "cheche-sms-api/repository/registration"
	routeMessage "cheche-sms-api/route/message"
	routeRegistration "cheche-sms-api/route/registration"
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

func InitRegistration(router *gin.Engine, authSvc *auth.Service) {
	regRepo := repoRegistration.NewRegistrationRepository()
	regService := registration.NewService(regRepo, authSvc)
	regHandler := handlerRegistration.NewHandler(regService)
	routeRegistration.RegisterRoutes(router, regHandler)
}

func InitAuth(router *gin.Engine, authSvc *auth.Service) {
	authHandler := handlerAuth.NewHandler(authSvc)
	api := router.Group("/api/v1")
	{
		api.POST("/login", authHandler.Login)
	}
}

// InitApp initializes all application modules.
func InitApp(router *gin.Engine, smppService *smpp.SMPPService, cfg *utils.Config) {
	// Initialize Shared Auth Service
	authSvc := auth.NewService(cfg)

	// API Group for authorized routes
	apiGroup := router.Group("")

	apiKeyModule := InitApiKey(apiGroup)
	InitMessage(apiGroup, apiKeyModule.AuthMiddleware, smppService, cfg)

	// Registration Routes (typically public)
	InitRegistration(router, authSvc)

	// Auth Routes
	InitAuth(router, authSvc)
}
