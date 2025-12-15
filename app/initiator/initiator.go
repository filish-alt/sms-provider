package initiator

import (
	handlerApiKey "cheche-sms-api/handler/apikey"
	"cheche-sms-api/handler/middleware"
	handlerRegistration "cheche-sms-api/handler/registration"
	"cheche-sms-api/modules/apikey"
	repository "cheche-sms-api/repository/apikey"
	routeApiKey "cheche-sms-api/route/api-key"

	// Message Module Imports
	handlerMessage "cheche-sms-api/handler/meesage" // Typo in package name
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

func InitRegistration(router *gin.Engine) {
	regRepo := repoRegistration.NewRegistrationRepository()
	regService := registration.NewService(regRepo)
	regHandler := handlerRegistration.NewHandler(regService)
	routeRegistration.RegisterRoutes(router, regHandler)
}

// InitApp initializes all application modules.
func InitApp(router *gin.Engine, smppService *smpp.SMPPService, cfg *utils.Config) {
	// API Group for authorized routes
	apiGroup := router.Group("") 

	apiKeyModule := InitApiKey(apiGroup)
	InitMessage(apiGroup, apiKeyModule.AuthMiddleware, smppService, cfg)
	
	// Registration Routes (typically public)
	InitRegistration(router)
}
