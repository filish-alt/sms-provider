package billing

import (
	"cheche-sms-api/repository"
	"cheche-sms-api/db"
	"cheche-sms-api/utils"
	"context"

	"github.com/google/uuid"
)

type billingRepository struct {
	q *db.Queries
}

func NewBillingRepository() repository.Billing {
	return &billingRepository{
		q: db.New(utils.DB),
	}
}

// Pricing Tiers

func (r *billingRepository) ListPricingTiers(ctx context.Context) ([]db.PricingTier, error) {
	return r.q.ListPricingTiers(ctx)
}

func (r *billingRepository) GetPricingTierByID(ctx context.Context, id uuid.UUID) (db.PricingTier, error) {
	return r.q.GetPricingTierByID(ctx, id)
}

func (r *billingRepository) CreatePricingTier(ctx context.Context, arg db.CreatePricingTierParams) (db.PricingTier, error) {
	return r.q.CreatePricingTier(ctx, arg)
}

func (r *billingRepository) UpdatePricingTier(ctx context.Context, arg db.UpdatePricingTierParams) (db.PricingTier, error) {
	return r.q.UpdatePricingTier(ctx, arg)
}

func (r *billingRepository) DeletePricingTier(ctx context.Context, id uuid.UUID) error {
	return r.q.DeletePricingTier(ctx, id)
}




