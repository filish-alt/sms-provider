package customerpricing

import (
	"cheche-sms-api/db"
	"cheche-sms-api/repository"
	"cheche-sms-api/utils"
	"context"

	"github.com/google/uuid"
)

type customerPricingRep struct {
	q *db.Queries
}

func NewBillingRepository() repository.CustomerPricing {
	return &customerPricingRep{
		q: db.New(utils.DB),
	}
}

func (r *customerPricingRep) CreateCustomerPricing(ctx context.Context, arg db.CreateCustomerPricingParams) (db.CustomerPricing, error) {
	return r.q.CreateCustomerPricing(ctx, arg)
}

func (r *customerPricingRep) GetCustomerPricingByID(ctx context.Context, id uuid.UUID) (db.CustomerPricing, error) {
	return r.q.GetCustomerPricingByID(ctx, id)
}

func (r *customerPricingRep) ListCustomerPricingByTenant(ctx context.Context, tenantID uuid.NullUUID) ([]db.CustomerPricing, error) {
	return r.q.ListCustomerPricingByTenant(ctx, tenantID)
}

func (r *customerPricingRep) UpdateCustomerPricing(ctx context.Context, arg db.UpdateCustomerPricingParams) (db.CustomerPricing, error) {
	return r.q.UpdateCustomerPricing(ctx, arg)
}

func (r *customerPricingRep) AddTenantCredit(ctx context.Context, arg db.CreateTenantCreditParams) (db.TenantCredit, error) {
	return r.q.CreateTenantCredit(ctx, arg)
}
