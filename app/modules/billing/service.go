package billing

import (
	"cheche-sms-api/db"
	"cheche-sms-api/dto"
	"cheche-sms-api/errors"
	"cheche-sms-api/logger"
	"cheche-sms-api/modules"
	"cheche-sms-api/repository"
	"encoding/json"

	"context"

	"github.com/google/uuid"
)

type Service struct {
	billingRepo repository.Billing
}

func NewService(billingRepo repository.Billing) modules.Billing {
	return &Service{
		billingRepo: billingRepo,
	}
}

func (s *Service) ListPackages(ctx context.Context) ([]dto.PricingTierResponse, error) {
	tiers, err := s.billingRepo.ListPricingTiers(ctx)
	if err != nil {
		err := errors.ErrUnableToGet.Wrap(err, "unable to fetch pricing tiers")
		logger.LogError(err, map[string]any{
			"function": "ListPackages",
			"Error":    "Unable to fetch pricing tiers",
		})
		return nil, err
	}

	var response []dto.PricingTierResponse
	for _, tier := range tiers {
		response = append(response, dto.PricingTierResponse{
			ID:             tier.ID,
			Name:           tier.Name,
			MinVolume:      tier.MinVolume,
			MaxVolume:      tier.MaxVolume,
			RatePerSegment: tier.RatePerSegment,
			Features:       json.RawMessage(tier.Features),
		})
	}

	return response, nil
}

func (s *Service) GetByPricingTierID(ctx context.Context, id string) (*dto.PricingTierResponse, error) {
	pid, err := uuid.Parse(id)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid id")
		logger.LogError(err, map[string]any{
			"id":    id,
			"error": "invalid id",
		})
		return nil, err
	}
	row, err := s.billingRepo.GetPricingTierByID(ctx, pid)
	if err != nil {
		return nil, err
	}
	return &dto.PricingTierResponse{
		ID:             row.ID,
		Name:           row.Name,
		MinVolume:      row.MinVolume,
		MaxVolume:      row.MaxVolume,
		RatePerSegment: row.RatePerSegment,
		Features:       json.RawMessage(row.Features),
	}, nil
}

func (s *Service) CreatePricingTier(ctx context.Context, input dto.PricingTierRequest) (*dto.PricingTierResponse, error) {
	featuresBytes, err := json.Marshal(input.Features)
	if err != nil {
		return nil, err
	}
	row, err := s.billingRepo.CreatePricingTier(ctx, db.CreatePricingTierParams{
		Name:           input.Name,
		MinVolume:      input.MinVolume,
		MaxVolume:      input.MaxVolume,
		RatePerSegment: input.RatePerSegment,
		Features:       featuresBytes,
	})
	if err != nil {
		err := errors.ErrUnableToCreate.Wrap(err, "unable to create pricing tier")
		logger.LogError(err, map[string]any{
			"function": "CreatePricingTier",
			"Error":    "Unable to create pricing tier",
		})
		return &dto.PricingTierResponse{}, err
	}
	return &dto.PricingTierResponse{
		ID:             row.ID,
		Name:           row.Name,
		MinVolume:      row.MinVolume,
		MaxVolume:      row.MaxVolume,
		RatePerSegment: row.RatePerSegment,
		Features:       json.RawMessage(row.Features),
	}, nil
}

func (s *Service) UpdatePricingTier(
	ctx context.Context,
	id string,
	input dto.UpdatePricingTierInput,
) (*dto.PricingTierResponse, error) {
	pId, err := uuid.Parse(id)
	if err != nil {

	}
	featuresBytes, err := json.Marshal(input.Features)
	if err != nil {
		return nil, err
	}

	row, err := s.billingRepo.UpdatePricingTier(ctx, db.UpdatePricingTierParams{
		ID:             pId,
		Name:           input.Name,
		MinVolume:      input.MinVolume,
		MaxVolume:      input.MaxVolume,
		RatePerSegment: input.RatePerSegment,
		Features:       featuresBytes,
	})
	if err != nil {
		err := errors.ErrUnableToUpdate.Wrap(err, "unable to update pricing tier")
		logger.LogError(err, map[string]any{
			"function": "UpdatePricingTier",
			"Error":    "Unable to update pricing tier",
		})
		return nil, err
	}
	return &dto.PricingTierResponse{
		ID:             row.ID,
		Name:           row.Name,
		MinVolume:      row.MinVolume,
		MaxVolume:      row.MaxVolume,
		RatePerSegment: row.RatePerSegment,
		Features:       json.RawMessage(row.Features),
	}, nil
}

func (s *Service) DeletePricingTier(ctx context.Context, id string) error {
	pid, err := uuid.Parse(id)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid tenant id")
		logger.LogError(err, map[string]any{
			"id": id,
		})
		return err
	}
	return s.billingRepo.DeletePricingTier(ctx, pid)
}
