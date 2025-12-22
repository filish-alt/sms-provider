-- name: CreateCustomerPricing :one
INSERT INTO public.customer_pricing (
    tenant_id,
    pricing_method,
    subscription_plan_id,
    pricing_tier_id,
    status,
    effective_start,
    number_sms,
    total_price
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING *;


-- name: GetCustomerPricingByID :one
SELECT *
FROM public.customer_pricing
WHERE id = $1;


-- name: ListCustomerPricingByTenant :many
SELECT *
FROM public.customer_pricing
WHERE tenant_id = $1
ORDER BY effective_start DESC;


-- name: UpdateCustomerPricing :one
UPDATE public.customer_pricing
SET
    pricing_method = $2,
    subscription_plan_id = $3,
    pricing_tier_id = $4,
    status = $5,
    effective_start = $6,
    number_sms = $7,
    total_price = $8
WHERE id = $1
RETURNING *;


-- name: DeleteCustomerPricing :exec
DELETE FROM public.customer_pricing
WHERE id = $1;
