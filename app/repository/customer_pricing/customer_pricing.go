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


//tenant credit
func (r *customerPricingRep) CreatTenantCredit(ctx context.Context, arg db.CreateTenantCreditParams) (db.TenantCredit, error) {
	return r.q.CreateTenantCredit(ctx, arg)
}


func (r *customerPricingRep) GetTenantCredits(ctx context.Context, tenantID uuid.UUID) (db.TenantCredit, error) {
	return r.q.GetTenantCredits(ctx, tenantID)
}

func (r *customerPricingRep) AddTenantCredits(ctx context.Context, arg db.AddTenantCreditsParams) (db.TenantCredit, error) {
	return r.q.AddTenantCredits(ctx, arg)
}

func (r *customerPricingRep) DeductTenantCredits(ctx context.Context, arg db.DeductTenantCreditsParams) (db.TenantCredit, error) {
	return r.q.DeductTenantCredits(ctx, arg)
}
