package customerpricing

import (
	"cheche-sms-api/db"
	"cheche-sms-api/dto"
	"cheche-sms-api/modules"
	"cheche-sms-api/repository"
	"cheche-sms-api/utils"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Service struct {
	customerPricingRepo repository.CustomerPricing
	billingRepo         repository.Billing
}

func NewService(customerPricingRepo repository.CustomerPricing, billingRepo repository.Billing) modules.CustomerPricing {
	return &Service{
		customerPricingRepo: customerPricingRepo,
		billingRepo:         billingRepo,
	}
}

func (s *Service) CreateCustomerPricing(ctx context.Context, tenantID string, req *dto.CustomerPricingRequest) (*dto.CustomerPricingResponse, error) {
	tenantUuid, err := uuid.Parse(tenantID)
	if err != nil {
		return nil, fmt.Errorf("invalid tenant id")
	}

	// 1. Get the Pricing Tier
	price, err := s.billingRepo.GetPricingTierByID(ctx, req.PricingTierID)
	if err != nil {
		return nil, fmt.Errorf("pricing tier not found")
	}

   smsCount := decimal.NewFromInt(int64(req.NumberSMS))
   totalPriceDecimal := price.RatePerSegment.Mul(smsCount)
   totalPriceInt := totalPriceDecimal.Round(0).IntPart()

  
	// 2. Create Customer Pricing Record
	pricingParams := db.CreateCustomerPricingParams{
		TenantID:           utils.UuidToNull(tenantUuid),
		PricingMethod:      db.PricingMethodSubscription,
		SubscriptionPlanID: utils.UuidToNull(req.PricingTierID),
		PricingTierID:      utils.UuidToNull(req.PricingTierID),
		Status:             "Active",
		EffectiveStart:     time.Now(),
		NumberSms:          req.NumberSMS,
		TotalPrice:         int32(totalPriceInt),
	}

	record, err := s.customerPricingRepo.CreateCustomerPricing(ctx, pricingParams)
	if err != nil {
		return nil, err
	}

	// 3. Add Credits to Tenant Balance
	_, err = s.customerPricingRepo.AddTenantCredit(ctx, db.CreateTenantCreditParams{
		TenantID:         tenantUuid,
		AvailableCredits: int64(req.NumberSMS),
		LastUpdatedAt:    time.Now(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to add credits: %v", err)
	}

	return &dto.CustomerPricingResponse{
		RecordID:       record.ID,
		TenantID:       tenantUuid,
		PricingTierID:  req.PricingTierID,
		Status:         record.Status,
		EffectiveStart: record.EffectiveStart,
		NumberSMS:      req.NumberSMS,
		TotalPrice:     req.TotalPrice,
	}, nil
}

func (s *Service) GetCustomerPricingByID(ctx context.Context, id string) (*dto.CustomerPricingResponse, error) {
	cpId, err := uuid.Parse(id)
	if err != nil {
      return nil, err
	}

	row, err := s.customerPricingRepo.GetCustomerPricingByID(ctx, cpId)
	if err != nil {
		return &dto.CustomerPricingResponse{}, err
	}
	return &dto.CustomerPricingResponse{
		RecordID:       row.ID,
		TenantID:       row.TenantID.UUID,
		PricingTierID:  row.PricingTierID.UUID,
		Status:         row.Status,
		EffectiveStart: row.EffectiveStart,
		NumberSMS:      row.NumberSms,
		TotalPrice:     row.TotalPrice,
	}, nil
}

func (s *Service) ListByTenant(ctx context.Context, tenantID string) ([]dto.CustomerPricing, error) {
	tId, err := uuid.Parse(tenantID)

	if err != nil {
      return nil, err
	}

	rows, err := s.customerPricingRepo.ListCustomerPricingByTenant(ctx, utils.UuidToNull(tId))
	if err != nil {
		return nil, err
	}

	out := make([]dto.CustomerPricing, 0, len(rows))
	for _, r := range rows {
		out = append(out, dto.CustomerPricing{
			ID:                 r.ID,
			TenantID:           r.TenantID.UUID,
			PricingMethod:      dto.PricingMethod(r.PricingMethod),
			SubscriptionPlanID: r.SubscriptionPlanID.UUID,
			PricingTierID:      r.PricingTierID.UUID,
			Status:             r.Status,
			EffectiveStart:     r.EffectiveStart,
			NumberSMS:          r.NumberSms,
			TotalPrice:         r.TotalPrice,
		})
	}
	return out, nil
}

func (s *Service) Update(
	ctx context.Context,
	id string,
	input dto.UpdateCustomerPricingInput,
) (dto.CustomerPricing, error) {

	cpid, err := uuid.Parse(id)

	if err != nil {

	}
	row, err := s.customerPricingRepo.UpdateCustomerPricing(ctx, db.UpdateCustomerPricingParams{
		ID:                 cpid,
		PricingMethod:      db.PricingMethod(input.PricingMethod),
		PricingTierID:      utils.UuidToNull(input.PricingTierID),
		Status:             input.Status,
		NumberSms:          input.NumberSMS,
		TotalPrice:         input.TotalPrice,
	})
	if err != nil {
		return dto.CustomerPricing{}, err
	}
	return dto.CustomerPricing{
		ID:                 row.ID,
		PricingMethod:      dto.PricingMethod(row.PricingMethod),
		SubscriptionPlanID: row.SubscriptionPlanID.UUID,
		PricingTierID:      row.PricingTierID.UUID,
		NumberSMS:          row.NumberSms,
		TotalPrice:         row.TotalPrice,
	}, nil
}
