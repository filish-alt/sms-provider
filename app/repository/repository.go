package repository

import (
	"cheche-sms-api/db"
	"context"

	"github.com/google/uuid"
)

type ApiKey interface {
	 Create(ctx context.Context, params db.CreateApiKeyParams) (db.CustomerApiKey, error)
	 GetByID(ctx context.Context, id uuid.UUID) (db.CustomerApiKey, error)
	 GetByHash(ctx context.Context, hash string) (db.CustomerApiKey, error)
	 ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]db.CustomerApiKey, error)
	 Revoke(ctx context.Context, params db.RevokeApiKeyParams) error



}