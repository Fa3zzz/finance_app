-- name: CreateMerchant :one
INSERT INTO merchants (name, created_at)
VALUES ($1, NOW())
RETURNING *;

-- name: GiveAllMerchants :many
SELECT * FROM merchants;

-- name: CreateMerchantAlias :one
INSERT INTO merchant_aliases (merchant_id, alias)
VALUES ($1, $2)
RETURNING *;

-- name: GetMerchantIDByAlias :one
SELECT merchant_id FROM merchant_aliases
WHERE alias = $1;