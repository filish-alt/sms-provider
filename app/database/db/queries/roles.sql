-- name: CreateRole :one
INSERT INTO roles (
    id,
    tenant_id,
    name,
    description,
    created_at,
    created_by
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetRoleByTenantAndName :one
SELECT * FROM roles
WHERE tenant_id = $1 AND name = $2
LIMIT 1;

-- name: GetRoleByID :one
SELECT * FROM roles
WHERE id = $1
LIMIT 1;

-- name: CreateUserRole :one
INSERT INTO user_roles (
    id,
    user_id,
    role_id,
    created_at,
    created_by
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetUserRolesByUserID :many
SELECT ur.id, ur.user_id, ur.role_id, ur.created_at, ur.created_by, r.name as role_name, r.description as role_description, r.tenant_id
FROM user_roles ur
JOIN roles r ON ur.role_id = r.id
WHERE ur.user_id = $1;

-- name: DeleteUserRole :exec
DELETE FROM user_roles
WHERE id = $1;

-- name: CheckUserRole :one
SELECT EXISTS (
    SELECT 1 
    FROM user_roles ur
    JOIN roles r ON ur.role_id = r.id
    WHERE ur.user_id = $1 AND r.tenant_id = $2 AND r.name = $3 AND ur.deleted_at IS NULL AND r.deleted_at IS NULL
);
