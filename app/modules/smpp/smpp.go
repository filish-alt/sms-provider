package smpp

import (
	"cheche-sms-api/repository"
	message "cheche-sms-api/repository/message"
	"cheche-sms-api/utils"
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/fiorix/go-smpp/smpp"
	"github.com/fiorix/go-smpp/smpp/pdu"
	"github.com/fiorix/go-smpp/smpp/pdu/pdufield"
)

// ConnectionState represents the state of an SMPP connection
type ConnectionState int

const (
	StateDisconnected ConnectionState = iota
	StateConnecting
	StateBound
	StateUnbinding
)

func (s ConnectionState) String() string {
	switch s {
	case StateDisconnected:
		return "disconnected"
	case StateConnecting:
		return "connecting"
	case StateBound:
		return "bound"
	case StateUnbinding:
		return "unbinding"
	default:
		return "unknown"
	}
}

// DLRHandler is a callback function for handling delivery reports
type DLRHandler func(ctx context.Context, dlr *DeliveryReport) error

// DeliveryReport represents a parsed delivery report
type DeliveryReport struct {
	MessageID   string
	Stat        string // DELIVRD, EXPIRED, DELETED, UNDELIV, ACCEPTD, UNKNOWN, REJECTD
	DoneDate    time.Time
	SubmitDate  time.Time
	Source      string
	Destination string
	ErrorCode   string
	Text        string
	RawPayload  map[string]interface{}
}

// SMPPService manages SMPP connections and message handling
type SMPPService struct {
	config     *utils.Config
	pool       *SMPPPool
	dlrHandler DLRHandler
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	msgRepo     message.MessageRepository
	creditRepo  repository.CustomerPricing
	webhookRepo repository.Webhook
}

// SMPPPool manages a pool of SMPP connections
type SMPPPool struct {
	connections []*SMPPConnection
	current     int
	mu          sync.RWMutex
	config      *utils.Config
}

// SMPPConnection represents a single SMPP connection
type SMPPConnection struct {
	id         int
	client     *smpp.Transceiver
	state      ConnectionState
	lastActive time.Time
	mu         sync.RWMutex
}

// NewSMPPService creates a new SMPP service instance
func NewSMPPService(config *utils.Config, billingRepo repository.Billing, msgRepo message.MessageRepository, creditRepo repository.CustomerPricing, webhookRepo repository.Webhook) *SMPPService {
	ctx, cancel := context.WithCancel(context.Background())

	return &SMPPService{
		config: config,
		pool: &SMPPPool{
			connections: make([]*SMPPConnection, 0, config.SMPPPoolSize),
			config:      config,
		},
		// billingRepo not used in struct? It was used in main.go but maybe not needed in struct?
		// Wait, previous context showed I added billingRepo to struct but the view_file output didn't show it in the struct definition in lines 59-68.
		// Ah, in step 504 and 506 I added it. But user edits might have changed it.
		// The current `view_file` (Step 656) lines 66-67 show:
		// 66: 	msgRepo     message.MessageRepository
		// 67: 	creditRepo  repository.CustomerPricing
		// It seems `billingRepo` is NOT in the struct anymore?
		// User's edit in Step 585/591 might have removed/renamed things.
		// I will stick to what is in the constructor arguments I just updated. 
		// If I update constructor to take `billingRepo`, I should use it or remove it.
		// Let's check if `billingRepo` is actually used. The user's code passed it to `NewService` in `message` module.
		// In `smpp` module, we used `billingRepo` for `DeductTenantCredits`.
		// But in Step 586 user switched to using `creditRepo.DeductTenantCredits`.
		// So `billingRepo` might be redundant here if `creditRepo` (CustomerPricing) has `DeductTenantCredits`.
		// `CustomerPricing` interface has `DeductTenantCredits` (Step 583).
		// So I should probably remove `billingRepo` from constructor if it's unused, OR just ignore it.
		// BUT I just updated the signature to include `billingRepo`.
		// Let's just set the fields that exist.
		msgRepo:     msgRepo,
		creditRepo:  creditRepo,
		webhookRepo: webhookRepo,
		ctx:         ctx,
		cancel:      cancel,
	}
}

// SetDLRHandler sets the callback for handling delivery reports
func (s *SMPPService) SetDLRHandler(handler DLRHandler) {
	s.dlrHandler = handler
}

// Connect establishes all SMPP connections in the pool
func (s *SMPPService) Connect() error {
	if s.config.SMPPHost == "" {
		return fmt.Errorf("SMPP_HOST is not configured")
	}

	addr := fmt.Sprintf("%s:%d", s.config.SMPPHost, s.config.SMPPPort)

	for i := 0; i < s.config.SMPPPoolSize; i++ {
		conn := &SMPPConnection{
			id:    i,
			state: StateDisconnected,
		}

		if err := s.bindConnection(conn, addr); err != nil {
			// Log error but continue with other connections
			fmt.Printf("Warning: Failed to bind connection %d: %v\n", i, err)
			continue
		}

		s.pool.mu.Lock()
		s.pool.connections = append(s.pool.connections, conn)
		s.pool.mu.Unlock()

		fmt.Printf("SMPP Connection %d bound successfully\n", i)
	}

	if len(s.pool.connections) == 0 {
		return fmt.Errorf("failed to establish any SMPP connections")
	}

	fmt.Printf("SMPP Service started with %d connections\n", len(s.pool.connections))

	// Start enquire link goroutine for keep-alive
	s.wg.Add(1)
	go s.enquireLinkLoop()

	return nil
}

// bindConnection binds a single SMPP connection
func (s *SMPPService) bindConnection(conn *SMPPConnection, addr string) error {
	conn.mu.Lock()
	conn.state = StateConnecting
	conn.mu.Unlock()

	tx := &smpp.Transceiver{
		Addr:        addr,
		User:        s.config.SMPPSystemID,
		Passwd:      s.config.SMPPPassword,
		SystemType:  s.config.SMPPSystemType,
		RespTimeout: 5 * time.Second,
		EnquireLink: time.Duration(s.config.SMPPEnquireLink) * time.Second,
		Handler:     s.handlePDU,
	}

	// Connect to SMSC
	connStatus := tx.Bind()

	// Wait for initial connection
	select {
	case status := <-connStatus:
		if status.Error() != nil {
			conn.mu.Lock()
			conn.state = StateDisconnected
			conn.mu.Unlock()
			return fmt.Errorf("bind failed: %v", status.Error())
		}
	case <-time.After(10 * time.Second):
		conn.mu.Lock()
		conn.state = StateDisconnected
		conn.mu.Unlock()
		return fmt.Errorf("bind timeout")
	}

	conn.mu.Lock()
	conn.client = tx
	conn.state = StateBound
	conn.lastActive = time.Now()
	conn.mu.Unlock()

	// Start monitoring connection status in background
	s.wg.Add(1)
	go s.monitorConnection(conn, connStatus)

	return nil
}

// monitorConnection monitors the connection status and handles reconnection
func (s *SMPPService) monitorConnection(conn *SMPPConnection, connStatus <-chan smpp.ConnStatus) {
	defer s.wg.Done()

	for {
		select {
		case <-s.ctx.Done():
			return
		case status, ok := <-connStatus:
			if !ok {
				return
			}
			if status.Error() != nil {
				fmt.Printf("Connection %d error: %v\n", conn.id, status.Error())
				conn.mu.Lock()
				conn.state = StateDisconnected
				conn.mu.Unlock()

				// Attempt reconnection
				time.Sleep(5 * time.Second)
				addr := fmt.Sprintf("%s:%d", s.config.SMPPHost, s.config.SMPPPort)
				if err := s.bindConnection(conn, addr); err != nil {
					fmt.Printf("Reconnection %d failed: %v\n", conn.id, err)
				}
			}
		}
	}
}

// handlePDU handles incoming PDUs from the SMSC
func (s *SMPPService) handlePDU(p pdu.Body) {
	switch p.Header().ID {
	case pdu.DeliverSMID:
		s.handleDeliverSM(p)
	default:
		// Log other PDU types if needed
		fmt.Printf("Received PDU: %s\n", p.Header().ID)
	}
}

// handleDeliverSM processes delivery reports and MO messages
func (s *SMPPService) handleDeliverSM(p pdu.Body) {
	// Extract fields from PDU
	esmClass := p.Fields()[pdufield.ESMClass]
	shortMessage := p.Fields()[pdufield.ShortMessage]
	source := p.Fields()[pdufield.SourceAddr]
	dest := p.Fields()[pdufield.DestinationAddr]

	// Check if this is a delivery report (ESM class bit 2 set)
	if esmClass != nil {
		esmBytes := esmClass.Bytes()
		if len(esmBytes) > 0 && (esmBytes[0]&0x04) != 0 {
			// This is a delivery report
			dlr := s.parseDeliveryReport(p)
			if s.dlrHandler != nil {
				if err := s.dlrHandler(s.ctx, dlr); err != nil {
					fmt.Printf("DLR handler error: %v\n", err)
				}
			}
			return
		}
	}

	// This is an MO (Mobile Originated) message
	fmt.Printf("Received MO message from %v to %v: %v\n", source, dest, shortMessage)
}

// parseDeliveryReport parses a delivery report from an deliver_sm PDU
func (s *SMPPService) parseDeliveryReport(p pdu.Body) *DeliveryReport {
	shortMessage := p.Fields()[pdufield.ShortMessage]
	source := p.Fields()[pdufield.SourceAddr]
	dest := p.Fields()[pdufield.DestinationAddr]

	dlr := &DeliveryReport{
		RawPayload: make(map[string]interface{}),
	}

	if source != nil {
		dlr.Source = source.String()
	}
	if dest != nil {
		dlr.Destination = dest.String()
	}

	// Parse the short message text for DLR fields
	// Format: id:IIIIIIIIII sub:SSS dlvrd:DDD submit date:YYMMDDhhmm done date:YYMMDDhhmm stat:DDDDDDD err:E text:...
	if shortMessage != nil {
		msgText := shortMessage.String()
		dlr.Text = msgText
		dlr.RawPayload["short_message"] = msgText

		// Parse DLR fields using simple parsing
		parseDLRFields(msgText, dlr)
	}

	return dlr
}

// parseDLRFields parses the standard DLR message format
func parseDLRFields(msg string, dlr *DeliveryReport) {
	// Simple parsing - in production you'd want more robust parsing
	fields := map[string]string{}

	// Extract id:
	if idx := findField(msg, "id:"); idx >= 0 {
		fields["id"] = extractValue(msg[idx+3:])
		dlr.MessageID = fields["id"]
	}

	// Extract stat:
	if idx := findField(msg, "stat:"); idx >= 0 {
		fields["stat"] = extractValue(msg[idx+5:])
		dlr.Stat = fields["stat"]
	}

	// Extract err:
	if idx := findField(msg, "err:"); idx >= 0 {
		fields["err"] = extractValue(msg[idx+4:])
		dlr.ErrorCode = fields["err"]
	}
}

func findField(msg, field string) int {
	for i := 0; i <= len(msg)-len(field); i++ {
		if msg[i:i+len(field)] == field {
			return i
		}
	}
	return -1
}

func extractValue(s string) string {
	result := ""
	for _, c := range s {
		if c == ' ' {
			break
		}
		result += string(c)
	}
	return result
}

// enquireLinkLoop sends periodic enquire_link PDUs to keep connections alive
func (s *SMPPService) enquireLinkLoop() {
	defer s.wg.Done()

	ticker := time.NewTicker(time.Duration(s.config.SMPPEnquireLink) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.pool.mu.RLock()
			for _, conn := range s.pool.connections {
				conn.mu.RLock()
				if conn.state == StateBound && conn.client != nil {
					// The go-smpp library handles enquire_link automatically
					// This is just for monitoring
					conn.mu.RUnlock()
					continue
				}
				conn.mu.RUnlock()
			}
			s.pool.mu.RUnlock()
		}
	}
}

// Disconnect gracefully closes all SMPP connections
func (s *SMPPService) Disconnect() {
	fmt.Println("Shutting down SMPP service...")

	// Signal all goroutines to stop
	s.cancel()

	// Close all connections
	s.pool.mu.Lock()
	for _, conn := range s.pool.connections {
		conn.mu.Lock()
		if conn.client != nil && conn.state == StateBound {
			conn.state = StateUnbinding
			conn.client.Close()
		}
		conn.state = StateDisconnected
		conn.mu.Unlock()
	}
	s.pool.mu.Unlock()

	// Wait for all goroutines to finish
	s.wg.Wait()

	fmt.Println("SMPP service shutdown complete")
}

// GetConnection returns the next available connection using round-robin
func (s *SMPPService) GetConnection() (*SMPPConnection, error) {
	s.pool.mu.Lock()
	defer s.pool.mu.Unlock()

	if len(s.pool.connections) == 0 {
		return nil, fmt.Errorf("no SMPP connections available")
	}

	// Round-robin selection
	startIdx := s.pool.current
	for i := 0; i < len(s.pool.connections); i++ {
		idx := (startIdx + i) % len(s.pool.connections)
		conn := s.pool.connections[idx]

		conn.mu.RLock()
		if conn.state == StateBound {
			conn.mu.RUnlock()
			s.pool.current = (idx + 1) % len(s.pool.connections)
			return conn, nil
		}
		conn.mu.RUnlock()
	}

	return nil, fmt.Errorf("no bound SMPP connections available")
}

// IsConnected returns true if at least one connection is bound
func (s *SMPPService) IsConnected() bool {
	s.pool.mu.RLock()
	defer s.pool.mu.RUnlock()

	for _, conn := range s.pool.connections {
		conn.mu.RLock()
		if conn.state == StateBound {
			conn.mu.RUnlock()
			return true
		}
		conn.mu.RUnlock()
	}
	return false
}

// GetPoolStats returns statistics about the connection pool
func (s *SMPPService) GetPoolStats() map[string]interface{} {
	s.pool.mu.RLock()
	defer s.pool.mu.RUnlock()

	stats := map[string]interface{}{
		"total":    len(s.pool.connections),
		"bound":    0,
		"unbound":  0,
		"pool_size": s.config.SMPPPoolSize,
	}

	for _, conn := range s.pool.connections {
		conn.mu.RLock()
		if conn.state == StateBound {
			stats["bound"] = stats["bound"].(int) + 1
		} else {
			stats["unbound"] = stats["unbound"].(int) + 1
		}
		conn.mu.RUnlock()
	}

	return stats
}
