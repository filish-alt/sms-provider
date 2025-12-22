-- name: CreateTenant :one
INSERT INTO tenants (
    name,
    domain,
    type,
    status
) VALUES (
    $1, $2, $3, 'Active'
) RETURNING *;

-- name: GetTenantByName :one
SELECT * FROM tenants
WHERE name = $1 LIMIT 1;

-- name: GetTenantByID :one
SELECT * FROM tenants
WHERE id = $1 LIMIT 1;

-- name: CreateUser :one
INSERT INTO user_accounts (
    tenant_id,
    user_id
) VALUES (
    $1, $2
) RETURNING *;


