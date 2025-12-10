package smpp

import (
	"cheche-sms-api/utils"
	"context"
	"encoding/json"
	"fmt"
	"time"
	"unicode/utf8"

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
	err = utils.ProduceMessage(ctx, utils.AppConfig.KafkaTopicSMS, []byte(key), msgBytes)
	if err != nil {
		return "", fmt.Errorf("failed to queue message to Kafka: %w", err)
	}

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
func (s *SMPPService) ConsumerDLRHandler(ctx context.Context, dlr *DeliveryReport) error {
	fmt.Printf("Processing DLR from Kafka: MessageID=%s, Status=%s\n", dlr.MessageID, dlr.Stat)
	// TODO: Update database state
	// TODO: Trigger webhook
	return nil
}
