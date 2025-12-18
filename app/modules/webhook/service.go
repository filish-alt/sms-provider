package webhook

import (
	"cheche-sms-api/db"
	"cheche-sms-api/dto"
	"cheche-sms-api/modules"
	"cheche-sms-api/repository"
	"cheche-sms-api/utils"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type service struct {
	repo repository.Webhook
}

func NewService(repo repository.Webhook) modules.Webhook {
	return &service{
		repo: repo,
	}
}

func (s *service) CreateWebhook(ctx context.Context, tenantID string, req *dto.CreateWebhookRequest) (*dto.WebhookResponse, error) {
	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		return nil, errors.New("invalid tenant ID")
	}

	params := db.CreateWebhookParams{
		TenantID:   utils.UuidToNull(tenantUUID),
		Url:        req.URL,
		EventTypes: req.EventTypes,
		Enabled:    true,
	}

	if req.Secret != "" {
		params.Secret = &req.Secret
	}

	wh, err := s.repo.CreateWebhook(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create webhook: %w", err)
	}

	return mapToDTO(wh), nil
}

func (s *service) ListWebhooks(ctx context.Context, tenantID string) ([]dto.WebhookResponse, error) {
	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		return nil, errors.New("invalid tenant ID")
	}

	webhooks, err := s.repo.ListWebhooksByTenant(ctx, uuid.NullUUID{UUID: tenantUUID, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("failed to list webhooks: %w", err)
	}

	responses := make([]dto.WebhookResponse, len(webhooks))
	for i, wh := range webhooks {
		responses[i] = *mapToDTO(wh)
	}

	return responses, nil
}

func (s *service) GetWebhook(ctx context.Context, tenantID, webhookID string) (*dto.WebhookResponse, error) {
	whUUID, err := uuid.Parse(webhookID)
	if err != nil {
		return nil, errors.New("invalid webhook ID")
	}

	wh, err := s.repo.GetWebhookByID(ctx, whUUID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("webhook not found")
		}
		return nil, fmt.Errorf("failed to get webhook: %w", err)
	}

	// Verify Tenant Ownership
	if wh.TenantID.UUID.String() != tenantID {
		return nil, errors.New("webhook not found")
	}

	return mapToDTO(wh), nil
}

func (s *service) UpdateWebhook(ctx context.Context, tenantID, webhookID string, req *dto.UpdateWebhookRequest) (*dto.WebhookResponse, error) {
	_, err := s.GetWebhook(ctx, tenantID, webhookID)
	if err != nil {
		return nil, err
	}

	whUUID, _ := uuid.Parse(webhookID) // Already verified in GetWebhook

	params := db.UpdateWebhookParams{
		ID: whUUID,
	}

	if req.URL != nil {
		params.Url = req.URL
	}
	if req.Secret != nil {
		params.Secret = req.Secret
	}
	if req.EventTypes != nil {
		params.EventTypes = req.EventTypes
	}
	if req.Enabled != nil {
		params.Enabled = req.Enabled
	}

	updated, err := s.repo.UpdateWebhook(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to update webhook: %w", err)
	}

	return mapToDTO(updated), nil
}

func (s *service) DeleteWebhook(ctx context.Context, tenantID, webhookID string) error {
	// Verify Ownership
	_, err := s.GetWebhook(ctx, tenantID, webhookID)
	if err != nil {
		return err
	}

	whUUID, _ := uuid.Parse(webhookID)
	return s.repo.DeleteWebhook(ctx, whUUID)
}

func mapToDTO(wh db.Webhook) *dto.WebhookResponse {
	return &dto.WebhookResponse{
		ID:         wh.ID.String(),
		TenantID:   wh.TenantID.UUID.String(),
		URL:        wh.Url,
		EventTypes: wh.EventTypes,
		Enabled:    wh.Enabled,
		CreatedAt:  wh.CreatedAt,
	}
}
