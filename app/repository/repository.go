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
	AddTenantCredit(ctx context.Context, arg db.CreateTenantCreditParams) (db.TenantCredit, error)


}