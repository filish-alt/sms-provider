package dto

import "time"

type CreateWebhookRequest struct {
	URL        string   `json:"url" binding:"required,url"`
	Secret     string   `json:"secret"` // Optional
	EventTypes []string `json:"event_types" binding:"required,min=1"`
}

type UpdateWebhookRequest struct {
	URL        *string   `json:"url,omitempty"`
	Secret     *string   `json:"secret,omitempty"`
	EventTypes []string  `json:"event_types,omitempty"`
	Enabled    *bool     `json:"enabled,omitempty"`
}

type WebhookResponse struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	URL        string    `json:"url"`
	EventTypes []string  `json:"event_types"`
	Enabled    bool      `json:"enabled"`
	CreatedAt  time.Time `json:"created_at"`
	// Secret is usually not returned for security, or returned masked.
	// For API key style, maybe we show it only on creation?
	// But webhooks usually just verify signature.
	// Let's omit secret in response for now.
}
