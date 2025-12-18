-- name: GetTenantCredits :one
SELECT * FROM tenant_credits
WHERE tenant_id = $1;

-- name: AddTenantCredits :one
UPDATE tenant_credits
SET 
    available_credits = available_credits + sqlc.arg(amount),
    last_updated_at = now()
WHERE tenant_id = $1
RETURNING *;

-- name: DeductTenantCredits :one
UPDATE tenant_credits
SET 
    available_credits = available_credits - sqlc.arg(amount),
    last_updated_at = now()
WHERE tenant_id = $1
RETURNING *;

-- name: CreateTenantCredit :one
INSERT INTO public.tenant_credits (
    tenant_id,
    available_credits,
    last_updated_at
) VALUES (
    $1, $2, $3)
RETURNING *;
