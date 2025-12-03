-- name: AddTransaction :one
INSERT INTO transactions (account_id, user_id, merchant_raw, description, amount, type, category, date, created_at, updated_at, is_subscription_candidate)
VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW(), NOW(), $8)
RETURNING *;

-- name: GetAllUserTransactions :many
SELECT * FROM transactions
WHERE user_id = $1
ORDER BY account_id ASC, category DESC, date DESC;

-- name: GetTransactionByID :one
SELECT * FROM transactions
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: UpdateTransactionMerchant :exec
UPDATE transactions
SET merchant_raw = $1
WHERE id = $2 AND user_id = $3;

-- name: UpdateTransactionCategory :exec
UPDATE transactions
SET category = $1
WHERE id = $2 AND user_id = $3;

-- name: UpdateTransactionDescription :exec
UPDATE transactions
SET description = $1
WHERE id = $2 AND user_id = $3;

-- name: DeleteTransaction :exec
UPDATE transactions
SET deleted_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: UpdateTransactionMerchantIDNormalized :exec
UPDATE transactions
SET merchant_normalized_id = $1
WHERE id = $2 AND user_id = $3;

-- name: GetMerchantRawByID :one
SELECT merchant_raw FROM transactions
WHERE id = $1 AND user_id = $2;


-- name: GetAllMerchantIDsFromTransactions :many
SELECT DISTINCT merchant_normalized_id FROM transactions
WHERE user_id = $1 AND merchant_normalized_id IS NOT NULL;

-- name: GetDateAndAmountByMerchantID :many
SELECT date, amount FROM transactions
WHERE user_id = $1 AND merchant_normalized_id = $2
ORDER BY date ASC;

-- name: GetTransactionTotalByTypeAndDateRange :one
SELECT COALESCE(SUM(amount), 0)::bigint AS total_spent
FROM transactions
WHERE user_id = $1
  AND category = $2
  AND EXTRACT(MONTH FROM date) = ($3)::int
  AND EXTRACT(YEAR  FROM date) = ($4)::int;