-- name: CreatePricingTier :one
INSERT INTO public.pricing_tiers (
    name,
    min_volume,
    max_volume,
    rate_per_segment,
    features
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING *;


-- name: GetPricingTierByID :one
SELECT *
FROM public.pricing_tiers
WHERE id = $1;


-- name: ListPricingTiers :many
SELECT *
FROM public.pricing_tiers
ORDER BY min_volume ASC;


-- name: UpdatePricingTier :one
UPDATE public.pricing_tiers
SET
    name = $2,
    min_volume = $3,
    max_volume = $4,
    rate_per_segment = $5,
    features = $6
WHERE id = $1
RETURNING *;


-- name: DeletePricingTier :exec
DELETE FROM public.pricing_tiers
WHERE id = $1;
