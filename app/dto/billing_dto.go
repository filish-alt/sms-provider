package dto

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type PricingMethod string

const (
	PricingMethodSubscription PricingMethod = "Subscription"
	PricingMethodPayAsYouGo   PricingMethod = "PayAsYouGo"
	PricingMethodTiered       PricingMethod = "Tiered"
	PricingMethodCustom       PricingMethod = "Custom"
)

type CustomerPricingRequest struct {
	PricingTierID uuid.UUID     `json:"pricing_tier_id" binding:"required"`
	PaymentMethod PricingMethod `json:"payment_method" binding:"omitempty"`
	NumberSMS     int32         `json:"number_sms" binding:"required"`
	TotalPrice    int32         `json:"total_price" binding:"required"`
}
type CustomerPricing struct {
	ID                 uuid.UUID
	TenantID           uuid.UUID
	PricingMethod      PricingMethod
	SubscriptionPlanID uuid.UUID
	PricingTierID      uuid.UUID
	Status             string
	EffectiveStart     time.Time
	NumberSMS          int32
	TotalPrice         int32
}

type CustomerPricingResponse struct {
	RecordID       uuid.UUID `json:"record_id"`
	TenantID       uuid.UUID `json:"tenant_id"`
	PricingTierID  uuid.UUID `json:"pricing_tier_id"`
	Status         string    `json:"status"`
	EffectiveStart time.Time `json:"effective_start"`
	NumberSMS      int32     `json:"number_sms"`
	TotalPrice     int32     `json:"total_price"`
}

type UpdateCustomerPricingInput struct {
	PricingMethod PricingMethod `json:"payment_method"`
	PricingTierID uuid.UUID     `json:"pricing_tier_id"`
	Status        string        `json:"status" `
	NumberSMS     int32         `json:"number_sms"`
	TotalPrice    int32         `json:"total_price" `
}

type PricingTierRequest struct {
	Name           string                 `json:"name"`
	MinVolume      *int32                 `json:"min_volume"`
	MaxVolume      *int32                 `json:"max_volume"`
	RatePerSegment decimal.Decimal        `json:"rate_per_segment"`
	Features       map[string]interface{} `json:"features"`
}

type PricingTierResponse struct {
	ID             uuid.UUID       `json:"id"`
	Name           string          `json:"name"`
	MinVolume      *int32          `json:"min_volume"`
	MaxVolume      *int32          `json:"max_volume"`
	RatePerSegment decimal.Decimal `json:"rate_per_segment"`
	Features       json.RawMessage `json:"features"`
}

type UpdatePricingTierInput struct {
	Name           string                 `json:"name"`
	MinVolume      *int32                 `json:"min_volume"`
	MaxVolume      *int32                 `json:"max_volume"`
	RatePerSegment decimal.Decimal        `json:"rate_per_segment"`
	Features       map[string]interface{} `json:"features"`
}
