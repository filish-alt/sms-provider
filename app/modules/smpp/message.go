package smpp

import (
	"cheche-sms-api/db"
	"cheche-sms-api/utils"
	"context"
	"encoding/json"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/fiorix/go-smpp/smpp"
	"github.com/fiorix/go-smpp/smpp/pdu/pdufield"
	"github.com/fiorix/go-smpp/smpp/pdu/pdutext"
)

// Encoding represents the message encoding type
type Encoding int

const (
	EncodingGSM7 Encoding = iota
	EncodingUCS2
)

func (e Encoding) String() string {
	switch e {
	case EncodingGSM7:
		return "GSM7"
	case EncodingUCS2:
		return "UCS2"
	default:
		return "unknown"
	}
}

// OutboundMessage represents a message to be sent via SMPP
type OutboundMessage struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	Sender         string            `json:"sender"`
	Destination    string            `json:"destination"`
	Content        string            `json:"content"`
	Encoding       Encoding          `json:"encoding"`
	ValidityPeriod int               `json:"validity_period"` // minutes
	DLRMask        int               `json:"dlr_mask"`        // 0=none, 1=success, 2=failure, 3=both
	Priority       int               `json:"priority"`
	Metadata       map[string]string `json:"metadata"`
	CreatedAt      time.Time         `json:"created_at"`
}

// SubmitResult represents the result of an SMS submission
type SubmitResult struct {
	Success   bool   `json:"success"`
	MessageID string `json:"message_id"` // SMSC message ID
	Error     string `json:"error,omitempty"`
}

// GSM7 character set (basic characters that fit in 7 bits)
var gsm7Chars = map[rune]bool{
	'@': true, '£': true, '$': true, '¥': true, 'è': true, 'é': true, 'ù': true, 'ì': true,
	'ò': true, 'Ç': true, '\n': true, 'Ø': true, 'ø': true, '\r': true, 'Å': true, 'å': true,
	'Δ': true, '_': true, 'Φ': true, 'Γ': true, 'Λ': true, 'Ω': true, 'Π': true, 'Ψ': true,
	'Σ': true, 'Θ': true, 'Ξ': true, 'Æ': true, 'æ': true, 'ß': true, 'É': true, ' ': true,
	'!': true, '"': true, '#': true, '¤': true, '%': true, '&': true, '\'': true, '(': true,
	')': true, '*': true, '+': true, ',': true, '-': true, '.': true, '/': true, '0': true,
	'1': true, '2': true, '3': true, '4': true, '5': true, '6': true, '7': true, '8': true,
	'9': true, ':': true, ';': true, '<': true, '=': true, '>': true, '?': true, '¡': true,
	'A': true, 'B': true, 'C': true, 'D': true, 'E': true, 'F': true, 'G': true, 'H': true,
	'I': true, 'J': true, 'K': true, 'L': true, 'M': true, 'N': true, 'O': true, 'P': true,
	'Q': true, 'R': true, 'S': true, 'T': true, 'U': true, 'V': true, 'W': true, 'X': true,
	'Y': true, 'Z': true, 'Ä': true, 'Ö': true, 'Ñ': true, 'Ü': true, '§': true, '¿': true,
	'a': true, 'b': true, 'c': true, 'd': true, 'e': true, 'f': true, 'g': true, 'h': true,
	'i': true, 'j': true, 'k': true, 'l': true, 'm': true, 'n': true, 'o': true, 'p': true,
	'q': true, 'r': true, 's': true, 't': true, 'u': true, 'v': true, 'w': true, 'x': true,
	'y': true, 'z': true, 'ä': true, 'ö': true, 'ñ': true, 'ü': true, 'à': true,
}

// GSM7 extended characters (require escape sequence, count as 2 characters)
var gsm7ExtendedChars = map[rune]bool{
	'|': true, '^': true, '€': true, '{': true, '}': true, '[': true, ']': true, '~': true, '\\': true,
}

// DetectEncoding determines if the message can be sent as GSM7 or requires UCS2
func DetectEncoding(message string) Encoding {
	for _, r := range message {
		if !gsm7Chars[r] && !gsm7ExtendedChars[r] {
			return EncodingUCS2
		}
	}
	return EncodingGSM7
}

// CalculateSegments calculates the number of SMS segments needed for a message
func CalculateSegments(message string, encoding Encoding) int {
	if encoding == EncodingGSM7 {
		// GSM7: 160 chars for single, 153 for concatenated
		charCount := 0
		for _, r := range message {
			if gsm7ExtendedChars[r] {
				charCount += 2 // Extended chars use escape sequence
			} else {
				charCount++
			}
		}

		if charCount <= 160 {
			return 1
		}
		return (charCount + 152) / 153 // Ceiling division
	}

	// UCS2: 70 chars for single, 67 for concatenated
	charCount := utf8.RuneCountInString(message)
	if charCount <= 70 {
		return 1
	}
	return (charCount + 66) / 67 // Ceiling division
}

// SubmitSM sends a message via SMPP
func (s *SMPPService) SubmitSM(ctx context.Context, msg *OutboundMessage) (*SubmitResult, error) {
	// Get a connection from the pool
	conn, err := s.GetConnection()
	if err != nil {
		return nil, fmt.Errorf("no connection available: %w", err)
	}

	// Auto-detect encoding if not specified
	if msg.Encoding == 0 {
		msg.Encoding = DetectEncoding(msg.Content)
	}

	// Encode the message content
	var text pdutext.Codec
	switch msg.Encoding {
	case EncodingUCS2:
		text = pdutext.UCS2(msg.Content)
	default:
		text = pdutext.Raw(msg.Content)
	}

	// Determine delivery report setting
	var register pdufield.DeliverySetting
	switch msg.DLRMask {
	case 1:
		register = pdufield.FinalDeliveryReceipt
	case 2:
		register = pdufield.FailureDeliveryReceipt
	case 3:
		register = pdufield.FinalDeliveryReceipt
	default:
		register = pdufield.NoDeliveryReceipt
	}

	// Build the ShortMessage
	sm := &smpp.ShortMessage{
		Src:           msg.Sender,
		Dst:           msg.Destination,
		Text:          text,
		Register:      register,
		SourceAddrTON: uint8(s.config.SMPPSourceTON),
		SourceAddrNPI: uint8(s.config.SMPPSourceNPI),
		DestAddrTON:   uint8(s.config.SMPPDestTON),
		DestAddrNPI:   uint8(s.config.SMPPDestNPI),
	}

	// Set validity period if specified
	if msg.ValidityPeriod > 0 {
		sm.Validity = time.Duration(msg.ValidityPeriod) * time.Minute
	}

	// Update last active
	conn.mu.Lock()
	conn.lastActive = time.Now()
	conn.mu.Unlock()

	// Submit the message
	sm, err = conn.client.Submit(sm)
	if err != nil {
		return &SubmitResult{
			Success: false,
			Error:   err.Error(),
		}, err
	}

	// Extract message ID from response
	messageID := sm.RespID()

	return &SubmitResult{
		Success:   true,
		MessageID: messageID,
	}, nil
}

// QueueMessage adds a message to the Kafka topic for async processing
func (s *SMPPService) QueueMessage(ctx context.Context, msg *OutboundMessage) (string, error) {
	// Set defaults
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now()
	}
	if msg.DLRMask == 0 {
		msg.DLRMask = 3 // Request both success and failure DLRs
	}

	// Auto-detect encoding
	msg.Encoding = DetectEncoding(msg.Content)

	// Serialize message
	msgBytes, err := json.Marshal(msg)
	if err != nil {
		return "", fmt.Errorf("failed to serialize message: %w", err)
	}

	// Use Message ID as key if available, otherwise TenantID
	key := msg.ID
	if key == "" {
		key = msg.TenantID
	}

	// Produce to Kafka
	fmt.Printf("Attempting to publish message %s to Kafka topic %s\n", msg.ID, utils.AppConfig.KafkaTopicSMS)
	err = utils.ProduceMessage(ctx, utils.AppConfig.KafkaTopicSMS, []byte(key), msgBytes)
	if err != nil {
		fmt.Printf("ERROR: Failed to publish to Kafka: %v\n", err)
		return "", fmt.Errorf("failed to queue message to Kafka: %w", err)
	}
	fmt.Printf("Successfully published message %s to Kafka\n", msg.ID)

	// Return Message ID as reference (in Kafka we don't get a stream ID like Redis, but offset is internal)
	// We can return the message ID itself
	return msg.ID, nil
}

// QueueDLR adds a delivery report to the DLR Kafka topic
func (s *SMPPService) QueueDLR(ctx context.Context, dlr *DeliveryReport) error {
	dlrBytes, err := json.Marshal(dlr)
	if err != nil {
		return fmt.Errorf("failed to serialize DLR: %w", err)
	}

	// Use MessageID as key to ensure ordering for same message if needed
	return utils.ProduceMessage(ctx, utils.AppConfig.KafkaTopicDLR, []byte(dlr.MessageID), dlrBytes)
}

// ProducerDLRHandler is the handler that queues DLRs from SMPP to Kafka
func (s *SMPPService) ProducerDLRHandler(ctx context.Context, dlr *DeliveryReport) error {
	// fmt.Printf("Queuing DLR: MessageID=%s, Status=%s\n", dlr.MessageID, dlr.Stat)
	return s.QueueDLR(ctx, dlr)
}


// ConsumerDLRHandler is the handler that processes DLRs from Kafka (e.g., update DB)
// ConsumerDLRHandler is the handler that processes DLRs from Kafka (e.g., update DB)
func (s *SMPPService) ConsumerDLRHandler(ctx context.Context, dlr *DeliveryReport) error {
	fmt.Printf("Processing DLR from Kafka: ExternalID=%s, Status=%s\n", dlr.MessageID, dlr.Stat)

	// Lookup message by External ID (SMSC ID)
	msg, err := s.msgRepo.GetByExternalMessageID(ctx, dlr.MessageID)
	if err != nil {
		fmt.Printf("Error finding message by external ID %s: %v\n", dlr.MessageID, err)
		return err
	}
	if msg == nil {
		fmt.Printf("Message with external ID %s not found (might be from previous run or unmapped)\n", dlr.MessageID)
		return nil
	}

	status := mapDLRStatusToAppStatus(dlr.Stat)

	// update message Status using internal UUID
	if err := s.msgRepo.UpdateStatus(ctx, msg.Id, status); err != nil {
		fmt.Printf("Error updating message status for ID %s: %v\n", msg.Id, err)
		return err 
	}

	// We already have the message, so we can proceed with billing and webhooks
	tenantUUID, err := uuid.Parse(msg.TenantId)
	if err != nil {
		fmt.Printf("Invalid tenant ID: %v\n", err)
		return nil 
	}

	if status == "Delivered" {
		// Deduct Credits
		_, err = s.creditRepo.DeductTenantCredits(ctx, db.DeductTenantCreditsParams{
			TenantID: tenantUUID,
			Amount:   int64(msg.Segments),
		})
		if err != nil {
			fmt.Printf("Error deducting credits for tenant %s: %v\n", msg.TenantId, err)
			return err 
		}
		fmt.Printf("Deducted %d credits for tenant %s\n", msg.Segments, msg.TenantId)
	}

	// Trigger Webhooks
	go func() {
		// New Context for background webhook
		bgCtx := context.Background()

		webhooks, err := s.webhookRepo.ListWebhooksByTenant(bgCtx, utils.UuidToNull(tenantUUID))
		if err != nil {
			fmt.Printf("Error fetching webhooks for tenant %s: %v\n", tenantUUID, err)
			return
		}

		for _, wh := range webhooks {
			shouldTrigger := false

			if len(wh.EventTypes) == 0 {
				shouldTrigger = true
			} else {
				for _, et := range wh.EventTypes {
					if et == "dlr" || et == "all" {
						shouldTrigger = true
						break
					}
				}
			}

			if shouldTrigger {
				payload := map[string]interface{}{
					"event": "dlr",
					"data": map[string]interface{}{
						"message_id": dlr.MessageID,
						"status":     status,
						"dlr_stat":   dlr.Stat,
						"timestamp":  time.Now(),
					},
				}
				
				// Handle nullable string for Secret
				var secretPtr *string
				if wh.Secret != nil {
					secretPtr = wh.Secret
				}

				if err := utils.SendWebhook(bgCtx, wh.Url, payload, secretPtr); err != nil {
					fmt.Printf("Failed to send webhook to %s: %v\n", wh.Url, err)
				} else {
					fmt.Printf("Webhook sent to %s for message %s\n", wh.Url, dlr.MessageID)
				}
			}
		}
	}()

	return nil
}

func mapDLRStatusToAppStatus(dlrStat string) string {
	switch dlrStat {
	case "DELIVRD":
		return "Delivered"
	case "EXPIRED":
		return "Expired"
	case "DELETED":
		return "Failed"
	case "UNDELIV":
		return "Undeliverable"
	case "ACCEPTD":
		return "Accepted"
	case "UNKNOWN":
		return "Failed"
	case "REJECTD":
		return "Failed"
	default:
		return "Sent"
	}
}
