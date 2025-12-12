-- name: CreateApiKey :one
INSERT INTO customer_api_keys (
  id, tenant_id, key_prefix, key_hash, status, description, 
  expires_at, created_at, created_by
) VALUES (
  $1, $2, $3, $4, $5, $6, 
  $7, $8, $9
)
RETURNING *;

-- name: GetApiKeyByID :one
SELECT * FROM customer_api_keys
WHERE id = $1 AND deleted_at IS NULL LIMIT 1;

-- name: GetApiKeyByHash :one
SELECT * FROM customer_api_keys
WHERE key_hash = $1 AND deleted_at IS NULL LIMIT 1;

-- name: ListApiKeysByTenant :many
SELECT * FROM customer_api_keys
WHERE tenant_id = $1 AND deleted_at IS NULL
ORDER BY created_at DESC;

-- name: RevokeApiKey :exec
UPDATE customer_api_keys 
SET status = 'Revoked', revoked_at = $1, deleted_at = $1, deleted_by = $2
WHERE id = $3 AND deleted_at IS NULL;
