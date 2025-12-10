package dto

import "time"

// SendMessageRequest is the request body for sending a single SMS
type SendMessageRequest struct {
	Sender      string `json:"sender" binding:"required"`
	ToNumber    string `json:"to_number" binding:"required"`
	Body        string `json:"body" binding:"required"`
	CallbackURL string `json:"callback_url,omitempty"`
}

// SendBulkMessageRequest is the request body for sending bulk SMS
type SendBulkMessageRequest struct {
	Sender      string   `json:"sender" binding:"required"`
	ToNumbers   []string `json:"to_numbers" binding:"required,min=1"`
	Body        string   `json:"body" binding:"required"`
	BatchName   string   `json:"batch_name,omitempty"`
	CallbackURL string   `json:"callback_url,omitempty"`
}

// MessageResponse is the response for a single message
type MessageResponse struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenant_id,omitempty"`
	Sender            string    `json:"sender"`
	ToNumber          string    `json:"to_number"`
	Body              string    `json:"body"`
	Segments          int32     `json:"segments"`
	TotalPrice        float64   `json:"total_price"`
	Status            string    `json:"status"`
	ExternalMessageID string    `json:"external_message_id,omitempty"`
	Direction         string    `json:"direction"`
	CreatedAt         time.Time `json:"created_at"`
}

// SendMessageResponse is the response after submitting a message
type SendMessageResponse struct {
	Success   bool            `json:"success"`
	MessageID string          `json:"message_id,omitempty"`
	Message   MessageResponse `json:"message,omitempty"`
	Error     string          `json:"error,omitempty"`
}

// SendBulkMessageResponse is the response after submitting bulk messages
type SendBulkMessageResponse struct {
	Success      bool   `json:"success"`
	BatchID      string `json:"batch_id,omitempty"`
	TotalQueued  int    `json:"total_queued"`
	TotalFailed  int    `json:"total_failed"`
	Error        string `json:"error,omitempty"`
}

// MessageListRequest is the query parameters for listing messages
type MessageListRequest struct {
	Page      int    `form:"page,default=1"`
	PageSize  int    `form:"page_size,default=20"`
	Status    string `form:"status"`
	Direction string `form:"direction"`
	ToNumber  string `form:"to_number"`
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
}

// MessageListResponse is the response for listing messages
type MessageListResponse struct {
	Messages   []MessageResponse `json:"messages"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalPages int               `json:"total_pages"`
}

// MessageStatusResponse is the response for message status query
type MessageStatusResponse struct {
	ID                string    `json:"id"`
	Status            string    `json:"status"`
	ExternalMessageID string    `json:"external_message_id,omitempty"`
	UpdatedAt         time.Time `json:"updated_at,omitempty"`
}
