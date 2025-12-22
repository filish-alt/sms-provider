-- name: CreateWebhook :one
INSERT INTO webhooks (
    tenant_id,
    url,
    secret,
    event_types,
    enabled
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: ListWebhooksByTenant :many
SELECT * FROM webhooks
WHERE tenant_id = $1 AND enabled = true;

-- name: GetWebhookByID :one
SELECT * FROM webhooks
WHERE id = $1 LIMIT 1;

-- name: UpdateWebhook :one
UPDATE webhooks
SET
    url = COALESCE(sqlc.narg(url), url),
    secret = COALESCE(sqlc.narg(secret), secret),
    event_types = COALESCE(sqlc.narg(event_types), event_types),
    enabled = COALESCE(sqlc.narg(enabled), enabled)
WHERE id = $1
RETURNING *;

-- name: DeleteWebhook :exec
DELETE FROM webhooks
WHERE id = $1;
