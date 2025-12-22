package apikey

import (
	"cheche-sms-api/db"
	"cheche-sms-api/dto"
	"cheche-sms-api/errors"
	"cheche-sms-api/logger"
	"cheche-sms-api/modules"
	"cheche-sms-api/repository"
	"cheche-sms-api/utils"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	repo repository.ApiKey
}

func NewService(repo repository.ApiKey) modules.Apikey {
	return &Service{repo: repo}
}

func (s *Service) CreateApiKey(ctx context.Context, tenantID, userID, description string) (*dto.CreateApiKeyResponse, error) {
	rawKey, err := generateSecureKey()
	if err != nil {
		generateErr := errors.ErrInternalServerError.Wrap(err, "failed to generate api key")
		logger.LogError(generateErr, map[string]any{
			"error": "failed to generate api key",
		})
		return nil, err
	}

	hashedKey := hashKey(rawKey)
	keyPrefix := rawKey[:8]

	// Convert IDs to UUID
	tid, err := uuid.Parse(tenantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid tenant id")
		logger.LogError(err, map[string]any{
			"tenant-id": tenantID,
		})
		return nil, err

	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid user id")
		logger.LogError(err, map[string]any{
			"user-id": userID,
		})
		return nil, err
	}

	newID := uuid.New()

	params := db.CreateApiKeyParams{
		ID:          newID,
		TenantID:    utils.UuidToNull(tid),
		KeyPrefix:   keyPrefix,
		KeyHash:     hashedKey,
		Status:      "Active",
		Description: &description,
		CreatedAt:   time.Now(),
		CreatedBy:   utils.UuidToNull(uid),
	}

	key, err := s.repo.Create(ctx, params)
	if err != nil {
		err := errors.ErrUnableToCreate.Wrap(err, "unable to create api key")
		logger.LogError(err, map[string]any{
			"Error": "Unable to create api key",
		})
		return nil, err

	}

	return &dto.CreateApiKeyResponse{
		ApiKeyResponse: dto.ApiKeyResponse{
			ID:          key.ID,
			KeyPrefix:   key.KeyPrefix,
			Description: key.Description,
			Status:      string(key.Status),
			CreatedAt:   key.CreatedAt,
		},
		SecretKey: rawKey,
	}, nil
}

func (s *Service) ListApiKeys(ctx context.Context, tenantID string) ([]dto.ApiKeyResponse, error) {
	tid, err := uuid.Parse(tenantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid tenant id")
		logger.LogError(err, map[string]any{
			"tenant-id": tenantID,
		})
		return nil, err
	}

	keys, err := s.repo.ListByTenant(ctx, utils.UuidToNull(tid))
	if err != nil {
		return nil, err
	}

	var responses []dto.ApiKeyResponse
	for _, k := range keys {
		resp := dto.ApiKeyResponse{
			ID:          k.ID,
			KeyPrefix:   k.KeyPrefix,
			Description: k.Description,
			Status:      string(k.Status),
			CreatedAt:   k.CreatedAt,
		}

		responses = append(responses, resp)
	}

	return responses, nil
}

func (s *Service) RevokeApiKey(ctx context.Context, id, tenantID, userID string) error {
	kid, err := uuid.Parse(id)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid id")
		logger.LogError(err, map[string]any{
			"id": id,
		})
		return err
	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid user id")
		logger.LogError(err, map[string]any{
			"user-id": userID,
		})
		return err
	}

	// Verify ownership
	key, err := s.repo.GetByID(ctx, kid)
	if err != nil {
		error := errors.ErrInternalServerError.Wrap(err, "api key not found")
		logger.LogError(error, map[string]any{
			"function": "Revoke api key",
		})
		return error
	}

	currentTenantID := key.TenantID.UUID.String()
	if currentTenantID != tenantID {
		wrappedErr := errors.ErrInternalServerError.Wrap(err, "api key not found")
		logger.LogError(wrappedErr, map[string]any{
			"function": "Revoke api key",
		})
		return wrappedErr
	}

	// Revoke
	now := time.Now()
	params := db.RevokeApiKeyParams{
		RevokedAt: &now,
		DeletedBy: utils.UuidToNull(uid),
		ID:        kid,
	}

	return s.repo.Revoke(ctx, params)
}

func (s *Service) ValidateApiKey(ctx context.Context, rawKey string) (string, string, error) {
	hashedKey := hashKey(rawKey)

	key, err := s.repo.GetByHash(ctx, hashedKey)
	if err != nil {
		return "", "", err
	}

	if key.Status != "Active" {
		return "", "", fmt.Errorf("api key is %s", key.Status)
	}

	if key.ExpiresAt != nil && key.ExpiresAt.Before(time.Now()) {
		err := errors.ErrAcessError.New("api key expired")
		logger.LogError(err, map[string]any{
			"function": "ValidateApiKey",
		})
		return "", "", fmt.Errorf("api key expired")
	}

	return key.TenantID.UUID.String(), key.ID.String(), nil
}

func generateSecureKey() (string, error) {
	bytes := make([]byte, 24)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "sk_live_" + hex.EncodeToString(bytes), nil
}

func hashKey(key string) string {
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:])
}
