-- name: CheckUserRole :one
SELECT EXISTS (
    SELECT 1 
    FROM user_roles ur
    JOIN roles r ON ur.role_id = r.id
    WHERE ur.user_id = $1 AND r.tenant_id = $2 AND r.name = $3 AND ur.deleted_at IS NULL AND r.deleted_at IS NULL
);
