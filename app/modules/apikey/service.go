package apikey

import (
	"cheche-sms-api/db"
	"cheche-sms-api/dto"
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
		return nil, fmt.Errorf("failed to generate key: %w", err)
	}

	hashedKey := hashKey(rawKey)
	keyPrefix := rawKey[:8]

	// Convert IDs to UUID
	tid, err := uuid.Parse(tenantID)
	if err != nil {
		return nil, fmt.Errorf("invalid tenant id: %w", err)
	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user id: %w", err)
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
		return nil, fmt.Errorf("db error: %w", err)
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
		return nil, fmt.Errorf("invalid tenant id: %w", err)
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
		return fmt.Errorf("invalid key id")
	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user id")
	}

	// Verify ownership
	key, err := s.repo.GetByID(ctx, kid)
	if err != nil {
		return err
	}

	currentTenantID := key.TenantID.UUID.String()
	if currentTenantID != tenantID {
		return fmt.Errorf("api key not found")
	}

	// Revoke
	now:=time.Now()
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
