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
	ListByTenant(ctx context.Context, tenantID uuid.NullUUID) ([]db.CustomerApiKey, error)
	Revoke(ctx context.Context, params db.RevokeApiKeyParams) error
}

type Billing interface {
	// Pricing Tiers
	ListPricingTiers(ctx context.Context) ([]db.PricingTier, error)
	GetPricingTierByID(ctx context.Context, id uuid.UUID) (db.PricingTier, error)
	CreatePricingTier(ctx context.Context, arg db.CreatePricingTierParams) (db.PricingTier, error)
	UpdatePricingTier(ctx context.Context, arg db.UpdatePricingTierParams) (db.PricingTier, error)
	DeletePricingTier(ctx context.Context, id uuid.UUID) error
}
type CustomerPricing interface {
	CreateCustomerPricing(ctx context.Context, arg db.CreateCustomerPricingParams) (db.CustomerPricing, error)
	GetCustomerPricingByID(ctx context.Context, id uuid.UUID) (db.CustomerPricing, error)
	ListCustomerPricingByTenant(ctx context.Context, tenantID uuid.NullUUID) ([]db.CustomerPricing, error)
	UpdateCustomerPricing(ctx context.Context, arg db.UpdateCustomerPricingParams) (db.CustomerPricing, error)
	CreatTenantCredit(ctx context.Context, arg db.CreateTenantCreditParams) (db.TenantCredit, error)
	// Credits
	GetTenantCredits(ctx context.Context, tenantID uuid.UUID) (db.TenantCredit, error)
	AddTenantCredits(ctx context.Context, arg db.AddTenantCreditsParams) (db.TenantCredit, error)
	DeductTenantCredits(ctx context.Context, arg db.DeductTenantCreditsParams) (db.TenantCredit, error)
}

type Webhook interface {
	CreateWebhook(ctx context.Context, arg db.CreateWebhookParams) (db.Webhook, error)
	ListWebhooksByTenant(ctx context.Context, tenantID uuid.NullUUID) ([]db.Webhook, error)
	GetWebhookByID(ctx context.Context, id uuid.UUID) (db.Webhook, error)
	UpdateWebhook(ctx context.Context, arg db.UpdateWebhookParams) (db.Webhook, error)
	DeleteWebhook(ctx context.Context, id uuid.UUID) error
}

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
