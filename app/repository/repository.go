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

type Tenant interface {
	CreateTenant(ctx context.Context, params db.CreateTenantParams) (db.Tenant, error)
	CreateUser(ctx context.Context, params db.CreateUserParams) (db.UserAccount, error)
	RegisterCompanyAndAdmin(ctx context.Context, tenantParams db.CreateTenantParams, userParams db.CreateUserParams) (*db.Tenant, *db.UserAccount, *db.Role, *db.UserRole, error)
	GetTenantByName(ctx context.Context, name string) (db.Tenant, error)
	GetTenantByID(ctx context.Context, id uuid.UUID) (db.Tenant, error)
	GetUserRolesByUserID(ctx context.Context, userID uuid.UUID) ([]db.GetUserRolesByUserIDRow, error)
	GetUserAccountByAuthUserID(ctx context.Context, authUserID uuid.UUID) (*db.UserAccount, error)
}
