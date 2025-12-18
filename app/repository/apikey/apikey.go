package apikey

import (
	"cheche-sms-api/db"
	"cheche-sms-api/repository"
	"cheche-sms-api/utils"
	"context"

	"github.com/google/uuid"
)

type ApiKeyRepository struct {
	q *db.Queries
}

func NewApiKeyRepository() repository.ApiKey {
	return &ApiKeyRepository{
		q: db.New(utils.DB),
	}
}

func (r *ApiKeyRepository) Create(ctx context.Context, params db.CreateApiKeyParams) (db.CustomerApiKey, error) {
	return r.q.CreateApiKey(ctx, params)
}

func (r *ApiKeyRepository) GetByID(ctx context.Context, id uuid.UUID) (db.CustomerApiKey, error) {
	return r.q.GetApiKeyByID(ctx, id)
}

func (r *ApiKeyRepository) GetByHash(ctx context.Context, hash string) (db.CustomerApiKey, error) {
	return r.q.GetApiKeyByHash(ctx, hash)
}

func (r *ApiKeyRepository) ListByTenant(ctx context.Context, tenantID uuid.NullUUID) ([]db.CustomerApiKey, error) {
	return r.q.ListApiKeysByTenant(ctx, tenantID)
}

func (r *ApiKeyRepository) Revoke(ctx context.Context, params db.RevokeApiKeyParams) error {
	return r.q.RevokeApiKey(ctx, params)
}
