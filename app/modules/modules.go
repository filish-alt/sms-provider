package modules

import (
	"cheche-sms-api/dto"
	"context"
)

type Apikey interface {
	CreateApiKey(ctx context.Context, tenantID, userID, description string) (*dto.CreateApiKeyResponse, error)
	ListApiKeys(ctx context.Context, tenantID string) ([]dto.ApiKeyResponse, error)
	RevokeApiKey(ctx context.Context, id, tenantID, userID string) error
	ValidateApiKey(ctx context.Context, rawKey string) (string, string, error)
}

type Message interface {
	SendMessage(ctx context.Context, tenantID, apiKeyID string, req *dto.SendMessageRequest) (*dto.SendMessageResponse, error)
	SendBulkMessages(ctx context.Context, tenantID, apiKeyID string, req *dto.SendBulkMessageRequest) (*dto.SendBulkMessageResponse, error)
	GetMessage(ctx context.Context, tenantID, messageID string) (*dto.MessageResponse, error)
	ListMessages(ctx context.Context, tenantID string, req *dto.MessageListRequest) (*dto.MessageListResponse, error)
	GetMessageStatus(ctx context.Context, tenantID, messageID string) (*dto.MessageStatusResponse, error)
}

type Billing interface {
	ListPackages(ctx context.Context) ([]dto.PricingTierResponse, error)
	GetByPricingTierID(ctx context.Context, id string) (*dto.PricingTierResponse, error)
	CreatePricingTier(ctx context.Context, input dto.PricingTierRequest) (*dto.PricingTierResponse, error)
	UpdatePricingTier(ctx context.Context, id string, input dto.UpdatePricingTierInput) (*dto.PricingTierResponse, error)
	DeletePricingTier(ctx context.Context, id string) error
}

type CustomerPricing interface {
	CreateCustomerPricing(ctx context.Context, tenantID string, req *dto.CustomerPricingRequest) (*dto.CustomerPricingResponse, error)
	GetCustomerPricingByID(ctx context.Context, id string) (*dto.CustomerPricingResponse, error)
	ListByTenant(ctx context.Context, tenantID string) ([]dto.CustomerPricing, error)
	Update(ctx context.Context, id string, input dto.UpdateCustomerPricingInput) (dto.CustomerPricing, error)
}

type Webhook interface {
	CreateWebhook(ctx context.Context, tenantID string, req *dto.CreateWebhookRequest) (*dto.WebhookResponse, error)
	ListWebhooks(ctx context.Context, tenantID string) ([]dto.WebhookResponse, error)
	GetWebhook(ctx context.Context, tenantID, webhookID string) (*dto.WebhookResponse, error)
	UpdateWebhook(ctx context.Context, tenantID, webhookID string, req *dto.UpdateWebhookRequest) (*dto.WebhookResponse, error)
	DeleteWebhook(ctx context.Context, tenantID, webhookID string) error
}


type Tenant interface {
	RegisterCompanyAndAdmin(ctx context.Context, req *dto.RegisterCompanyAndAdminRequest) (*dto.RegisterCompanyAndAdminResponse, error)
	
}
