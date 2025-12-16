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

type Tenant interface {
	RegisterCompanyAndAdmin(ctx context.Context, req *dto.RegisterCompanyAndAdminRequest) (*dto.RegisterCompanyAndAdminResponse, error)
}
