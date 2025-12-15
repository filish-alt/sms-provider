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

type Registration interface {
	CreateTenant(ctx context.Context, params db.CreateTenantParams) (db.Tenant, error)
	CreateUser(ctx context.Context, params db.CreateUserParams) (db.UserAccount, error)
	GetTenantByName(ctx context.Context, name string) (db.Tenant, error)
	GetUserByUsername(ctx context.Context, username string) (db.UserAccount, error)
	GetUserByEmail(ctx context.Context, email *string) (db.UserAccount, error)
	GetTenantByID(ctx context.Context, id uuid.UUID) (db.Tenant, error)
}