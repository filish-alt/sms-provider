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
    username,
    password_hash,
    first_name,
    last_name,
    phone_number,
    email,
    status
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, 'Active'
) RETURNING *;

-- name: GetUserByUsername :one
SELECT * FROM user_accounts
WHERE username = $1 LIMIT 1;

-- name: GetUserByEmail :one
SELECT * FROM user_accounts
WHERE email = $1 LIMIT 1;
