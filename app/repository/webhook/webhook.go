package webhook

import (
	"cheche-sms-api/db"
	"cheche-sms-api/repository"
	"cheche-sms-api/utils"
	"context"

	"github.com/google/uuid"
)

type webhookRepository struct {
	q *db.Queries
}

func NewWebhookRepository() repository.Webhook {
	return &webhookRepository{
		q: db.New(utils.DB),
	}
}

func (r *webhookRepository) CreateWebhook(ctx context.Context, arg db.CreateWebhookParams) (db.Webhook, error) {
	return r.q.CreateWebhook(ctx, arg)
}

func (r *webhookRepository) ListWebhooksByTenant(ctx context.Context, tenantID uuid.NullUUID) ([]db.Webhook, error) {
	return r.q.ListWebhooksByTenant(ctx, tenantID)
}

func (r *webhookRepository) GetWebhookByID(ctx context.Context, id uuid.UUID) (db.Webhook, error) {
	return r.q.GetWebhookByID(ctx, id)
}

func (r *webhookRepository) UpdateWebhook(ctx context.Context, arg db.UpdateWebhookParams) (db.Webhook, error) {
	return r.q.UpdateWebhook(ctx, arg)
}

func (r *webhookRepository) DeleteWebhook(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteWebhook(ctx, id)
}
