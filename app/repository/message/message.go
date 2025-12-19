package repository

import (
	"cheche-sms-api/model"
	"cheche-sms-api/utils"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// MessageRepository handles database operations for messages
type MessageRepository struct{}

// NewMessageRepository creates a new MessageRepository
func NewMessageRepository() *MessageRepository {
	return &MessageRepository{}
}

// Create inserts a new message into the database
func (r *MessageRepository) Create(ctx context.Context, msg *model.Messages) error {
	query := `
		INSERT INTO messages (
			id, tenant_id, batch_id, api_key_id, sender_id, to_number, body, 
			segments, total_price, gateway_route_id, status, external_message_id, 
			created_at, direction
		) VALUES (
			$1, NULLIF($2, '')::uuid, NULLIF($3, '')::uuid, NULLIF($4, '')::uuid, 
			NULLIF($5, '')::uuid, $6, $7, $8, $9, NULLIF($10, '')::uuid, 
			$11, NULLIF($12, ''), $13, $14
		)`

	_, err := utils.DB.Exec(ctx, query,
		msg.Id, msg.TenantId, msg.BatchId, msg.ApiKeyId, msg.SenderId,
		msg.ToNumber, msg.Body, msg.Segments, msg.TotalPrice, msg.GatewayRouteId,
		msg.Status, msg.ExternalMessageId, msg.CreatedAt, msg.Direction,
	)
	return err
}

// GetByID retrieves a message by ID
func (r *MessageRepository) GetByID(ctx context.Context, id string) (*model.Messages, error) {
	query := `
		SELECT id, tenant_id, batch_id, api_key_id, sender_id, to_number, body,
			segments, total_price, gateway_route_id, status, external_message_id,
			created_at, direction
		FROM messages
		WHERE id = $1`

	var msg model.Messages
	err := utils.DB.QueryRow(ctx, query, id).Scan(
		&msg.Id, &msg.TenantId, &msg.BatchId, &msg.ApiKeyId, &msg.SenderId,
		&msg.ToNumber, &msg.Body, &msg.Segments, &msg.TotalPrice, &msg.GatewayRouteId,
		&msg.Status, &msg.ExternalMessageId, &msg.CreatedAt, &msg.Direction,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

// GetByTenantID retrieves messages by tenant ID with pagination
func (r *MessageRepository) GetByTenantID(ctx context.Context, tenantID string, limit, offset int) ([]model.Messages, int64, error) {
	// Get total count
	countQuery := `SELECT COUNT(*) FROM messages WHERE tenant_id = $1`
	var total int64
	err := utils.DB.QueryRow(ctx, countQuery, tenantID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get messages
	query := `
		SELECT id, tenant_id, batch_id, api_key_id, sender_id, to_number, body,
			segments, total_price, gateway_route_id, status, external_message_id,
			created_at, direction
		FROM messages
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := utils.DB.Query(ctx, query, tenantID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var messages []model.Messages
	for rows.Next() {
		var msg model.Messages
		err := rows.Scan(
			&msg.Id, &msg.TenantId, &msg.BatchId, &msg.ApiKeyId, &msg.SenderId,
			&msg.ToNumber, &msg.Body, &msg.Segments, &msg.TotalPrice, &msg.GatewayRouteId,
			&msg.Status, &msg.ExternalMessageId, &msg.CreatedAt, &msg.Direction,
		)
		if err != nil {
			return nil, 0, err
		}
		messages = append(messages, msg)
	}

	return messages, total, nil
}

// UpdateStatus updates the status of a message
func (r *MessageRepository) UpdateStatus(ctx context.Context, id, status string) error {
	query := `UPDATE messages SET status = $1 WHERE id = $2`
	_, err := utils.DB.Exec(ctx, query, status, id)
	return err
}

// UpdateExternalMessageID updates the external message ID (SMSC ID)
func (r *MessageRepository) UpdateExternalMessageID(ctx context.Context, id, externalID string) error {
	query := `UPDATE messages SET external_message_id = $1 WHERE id = $2`
	_, err := utils.DB.Exec(ctx, query, externalID, id)
	return err
}



// GetByExternalMessageID retrieves a message by its external (SMSC) message ID
func (r *MessageRepository) GetByExternalMessageID(ctx context.Context, externalID string) (*model.Messages, error) {
	query := `
		SELECT id, tenant_id, batch_id, api_key_id, sender_id, to_number, body,
			segments, total_price, gateway_route_id, status, external_message_id,
			created_at, direction
		FROM messages
		WHERE external_message_id = $1`

	var msg model.Messages
	err := utils.DB.QueryRow(ctx, query, externalID).Scan(
		&msg.Id, &msg.TenantId, &msg.BatchId, &msg.ApiKeyId, &msg.SenderId,
		&msg.ToNumber, &msg.Body, &msg.Segments, &msg.TotalPrice, &msg.GatewayRouteId,
		&msg.Status, &msg.ExternalMessageId, &msg.CreatedAt, &msg.Direction,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

// ListWithFilters retrieves messages with various filters
func (r *MessageRepository) ListWithFilters(ctx context.Context, tenantID string, filters map[string]interface{}, limit, offset int) ([]model.Messages, int64, error) {
	baseQuery := `FROM messages WHERE tenant_id = $1`
	args := []interface{}{tenantID}
	argIndex := 2

	// Build dynamic filters
	if status, ok := filters["status"].(string); ok && status != "" {
		baseQuery += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}
	if direction, ok := filters["direction"].(string); ok && direction != "" {
		baseQuery += fmt.Sprintf(" AND direction = $%d", argIndex)
		args = append(args, direction)
		argIndex++
	}
	if toNumber, ok := filters["to_number"].(string); ok && toNumber != "" {
		baseQuery += fmt.Sprintf(" AND to_number = $%d", argIndex)
		args = append(args, toNumber)
		argIndex++
	}

	// Get total count
	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := utils.DB.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get messages
	selectQuery := `
		SELECT id, tenant_id, batch_id, api_key_id, sender_id, to_number, body,
			segments, total_price, gateway_route_id, status, external_message_id,
			created_at, direction ` + baseQuery + 
		fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, limit, offset)

	rows, err := utils.DB.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var messages []model.Messages
	for rows.Next() {
		var msg model.Messages
		err := rows.Scan(
			&msg.Id, &msg.TenantId, &msg.BatchId, &msg.ApiKeyId, &msg.SenderId,
			&msg.ToNumber, &msg.Body, &msg.Segments, &msg.TotalPrice, &msg.GatewayRouteId,
			&msg.Status, &msg.ExternalMessageId, &msg.CreatedAt, &msg.Direction,
		)
		if err != nil {
			return nil, 0, err
		}
		messages = append(messages, msg)
	}

	return messages, total, nil
}
