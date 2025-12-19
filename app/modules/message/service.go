package message

import (
	"cheche-sms-api/dto"
	"cheche-sms-api/model"
	"cheche-sms-api/modules"
	"cheche-sms-api/modules/smpp"
	"cheche-sms-api/repository" // Import repository package
	repositoryMessage "cheche-sms-api/repository/message"
	"cheche-sms-api/utils"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Service handles message business logic
type Service struct {
	repo        *repositoryMessage.MessageRepository
	billingRepo repository.Billing
	customerCredit  repository.CustomerPricing
	smppService *smpp.SMPPService
	config      *utils.Config
}

// NewService creates a new message service
func NewService(repo *repositoryMessage.MessageRepository,customerCredit  repository.CustomerPricing, billingRepo repository.Billing, smppService *smpp.SMPPService, config *utils.Config) modules.Message {
	return &Service{
		repo:        repo,
		customerCredit: customerCredit,
		billingRepo: billingRepo,
		smppService: smppService,
		config:      config,
	}
}

// SendMessage sends a single SMS message
func (s *Service) SendMessage(ctx context.Context, tenantID, apiKeyID string, req *dto.SendMessageRequest) (*dto.SendMessageResponse, error) {
	fmt.Printf("[SendMessage] Starting - TenantID: %s, To: %s\n", tenantID, req.ToNumber)
	// Generate message ID
	msgID := uuid.New().String()
	fmt.Printf("[SendMessage] Generated MessageID: %s\n", msgID)

	// Detect encoding and calculate segments
	encoding := smpp.DetectEncoding(req.Body)
	segments := smpp.CalculateSegments(req.Body, encoding)
	fmt.Printf("[SendMessage] Encoding: %v, Segments: %d\n", encoding, segments)

	// BILLING: Check Balance (No Deduction)
	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		return nil, fmt.Errorf("invalid tenant ID")
	}

	credits, err := s.customerCredit.GetTenantCredits(ctx, tenantUUID)
	if err != nil {
		return nil, fmt.Errorf("failed to check credits: %v", err)
	}

	if credits.AvailableCredits < int64(segments) {
		return &dto.SendMessageResponse{
			Success: false,
			Error:   "Insufficient credits",
		}, nil
	}

	// Create message record
	msg := &model.Messages{
		Id:        msgID,
		TenantId:  tenantID,
		ApiKeyId:  utils.StringToNull(apiKeyID),
		ToNumber:  req.ToNumber,
		Body:      req.Body,
		Segments:  int32(segments),
		Status:    "Queued", // Using correct ENUM value
		Direction: "Outbound",
		CreatedAt: time.Now(),
	}

	// Save to database
	fmt.Printf("[SendMessage] Saving to database...\n")
	if err := s.repo.Create(ctx, msg); err != nil {
		fmt.Printf("[SendMessage] ERROR: Failed to save to DB: %v\n", err)
		return &dto.SendMessageResponse{
			Success: false,
			Error:   fmt.Sprintf("Failed to create message: %v", err),
		}, err
	}
	fmt.Printf("[SendMessage] Saved to database successfully\n")

	// Queue message for SMPP delivery
	fmt.Printf("[SendMessage] Creating outbound message for Kafka...\n")
	outboundMsg := &smpp.OutboundMessage{
		ID:          msgID,
		TenantID:    tenantID,
		Sender:      req.Sender,
		Destination: req.ToNumber,
		Content:     req.Body,
		Encoding:    encoding,
		DLRMask:     3, // Request both success and failure DLRs
		CreatedAt:   time.Now(),
	}

	fmt.Printf("[SendMessage] Calling QueueMessage...\n")
	_, err = s.smppService.QueueMessage(ctx, outboundMsg)
	fmt.Printf("[SendMessage] QueueMessage returned, err=%v\n", err)
	if err != nil {
		// Update status to failed
		s.repo.UpdateStatus(ctx, msgID, "Failed")
		return &dto.SendMessageResponse{
			Success:   false,
			MessageID: msgID,
			Error:     fmt.Sprintf("Failed to queue message: %v", err),
		}, err
	}

	return &dto.SendMessageResponse{
		Success:   true,
		MessageID: msgID,
		Message: dto.MessageResponse{
			ID:        msgID,
			TenantID:  tenantID,
			Sender:    req.Sender,
			ToNumber:  req.ToNumber,
			Body:      req.Body,
			Segments:  int32(segments),
			Status:    "Queued",
			Direction: "Outbound",
			CreatedAt: msg.CreatedAt,
		},
	}, nil
}

// SendBulkMessages sends multiple SMS messages
func (s *Service) SendBulkMessages(ctx context.Context, tenantID, apiKeyID string, req *dto.SendBulkMessageRequest) (*dto.SendBulkMessageResponse, error) {
	batchID := uuid.New().String()
	totalQueued := 0
	totalFailed := 0

	for _, toNumber := range req.ToNumbers {
		singleReq := &dto.SendMessageRequest{
			Sender:   req.Sender,
			ToNumber: toNumber,
			Body:     req.Body,
		}

		_, err := s.SendMessage(ctx, tenantID, apiKeyID, singleReq)
		if err != nil {
			totalFailed++
		} else {
			totalQueued++
		}
	}

	return &dto.SendBulkMessageResponse{
		Success:     totalFailed == 0,
		BatchID:     batchID,
		TotalQueued: totalQueued,
		TotalFailed: totalFailed,
	}, nil
}

// GetMessage retrieves a message by ID
func (s *Service) GetMessage(ctx context.Context, tenantID, messageID string) (*dto.MessageResponse, error) {
	msg, err := s.repo.GetByID(ctx, messageID)
	if err != nil {
		return nil, err
	}
	if msg == nil {
		return nil, nil
	}

	// Verify tenant ownership
	if msg.TenantId != tenantID {
		return nil, fmt.Errorf("message not found")
	}

	return &dto.MessageResponse{
		ID:                msg.Id,
		TenantID:          msg.TenantId,
		ToNumber:          msg.ToNumber,
		Body:              msg.Body,
		Segments:          msg.Segments,
		TotalPrice:        msg.TotalPrice,
		Status:            msg.Status,
		ExternalMessageID: msg.ExternalMessageId.String,
		Direction:         msg.Direction,
		CreatedAt:         msg.CreatedAt,
	}, nil
}

// ListMessages lists messages for a tenant with filters
func (s *Service) ListMessages(ctx context.Context, tenantID string, req *dto.MessageListRequest) (*dto.MessageListResponse, error) {
	// Set defaults
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	offset := (req.Page - 1) * req.PageSize

	// Build filters
	filters := map[string]interface{}{}
	if req.Status != "" {
		filters["status"] = req.Status
	}
	if req.Direction != "" {
		filters["direction"] = req.Direction
	}
	if req.ToNumber != "" {
		filters["to_number"] = req.ToNumber
	}

	messages, total, err := s.repo.ListWithFilters(ctx, tenantID, filters, req.PageSize, offset)
	if err != nil {
		return nil, err
	}

	// Convert to response
	responseMessages := make([]dto.MessageResponse, len(messages))
	for i, msg := range messages {
		responseMessages[i] = dto.MessageResponse{
			ID:                msg.Id,
			TenantID:          msg.TenantId,
			ToNumber:          msg.ToNumber,
			Body:              msg.Body,
			Segments:          msg.Segments,
			TotalPrice:        msg.TotalPrice,
			Status:            msg.Status,
			ExternalMessageID: msg.ExternalMessageId.String,
			Direction:         msg.Direction,
			CreatedAt:         msg.CreatedAt,
		}
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	return &dto.MessageListResponse{
		Messages:   responseMessages,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// GetMessageStatus retrieves the status of a message
func (s *Service) GetMessageStatus(ctx context.Context, tenantID, messageID string) (*dto.MessageStatusResponse, error) {
	msg, err := s.repo.GetByID(ctx, messageID)
	if err != nil {
		return nil, err
	}
	if msg == nil || msg.TenantId != tenantID {
		return nil, nil
	}

	return &dto.MessageStatusResponse{
		ID:                msg.Id,
		Status:            msg.Status,
		ExternalMessageID: msg.ExternalMessageId.String,
	}, nil
}
