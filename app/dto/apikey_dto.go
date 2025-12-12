package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateApiKeyRequest struct {
	Description string `json:"description" binding:"required"`
}

type ApiKeyResponse struct {
	ID          uuid.UUID `json:"id"`
	KeyPrefix   string    `json:"key_prefix"`
	Description *string   `json:"description,omitempty"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	LastUsedAt  time.Time `json:"last_used_at,omitempty"`
}

type CreateApiKeyResponse struct {
	ApiKeyResponse
	SecretKey string `json:"secret_key"`
}
