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


-- name: GetLastMonthTransactionsByCategory :many
SELECT 
    category,
    COALESCE(SUM(amount), 0)::bigint AS total_spent,
    merchant_normalized_id,
    is_subscription_candidate
FROM transactions
WHERE user_id = $1
  AND date >= DATE_TRUNC('month', CURRENT_DATE) - INTERVAL '1 month'
  AND date < DATE_TRUNC('month', CURRENT_DATE)
GROUP BY category
ORDER BY total_spent DESC;

-- name: GetThisMonthTotalForCategory :one
SELECT 
    COALESCE(SUM(amount), 0)::bigint AS total_spent
FROM transactions
WHERE user_id = $1
  AND category = $2
  AND date >= DATE_TRUNC('month', CURRENT_DATE)
  AND date <  DATE_TRUNC('month', CURRENT_DATE) + INTERVAL '1 month';

-- name: GetTotalTransactionAmountByCategoryForThisMonth :one
SELECT 
    COALESCE(SUM(amount), 0)::bigint AS total_spent,
    COUNT(*) AS transaction_count
FROM transactions
WHERE user_id = $1
  AND category = $2
  AND date >= DATE_TRUNC('month', CURRENT_DATE)
  AND date <  DATE_TRUNC('month', CURRENT_DATE) + INTERVAL '1 month';


-- name: GetAverageTransactionAmountByCategoryForThisMonth :one
SELECT 
    COALESCE(AVG(amount), 0)::bigint AS total_spent
FROM transactions
WHERE user_id = $1
  AND category = $2
  AND date >= DATE_TRUNC('month', CURRENT_DATE)
  AND date <  DATE_TRUNC('month', CURRENT_DATE) + INTERVAL '1 month';

-- name: GetTransactionAmountByTypeForThisMonth :one
SELECT
    COALESCE(SUM(amount), 0)::bigint AS total_spent
FROM transactions
WHERE user_id = $1
  AND type = $2
  AND date >= DATE_TRUNC('month', CURRENT_DATE)
  AND date <  DATE_TRUNC('month', CURRENT_DATE) + INTERVAL '1 month';

-- name: GetTopFiveCategoriesAndAmounts :many
SELECT 
    category,
    COALESCE(SUM(amount), 0)::bigint AS total_spent
FROM transactions
WHERE user_id = $1
  AND date >= DATE_TRUNC('month', CURRENT_DATE)
  AND date <  DATE_TRUNC('month', CURRENT_DATE) + INTERVAL '1 month'
GROUP BY category
ORDER BY total_spent DESC
LIMIT 5;

-- name: GetCatergoriesAndAmounts :many
SELECT 
    category,
    COALESCE(SUM(amount), 0)::bigint AS total_spent
FROM transactions
WHERE user_id = $1
  AND date >= DATE_TRUNC('month', CURRENT_DATE)
  AND date <  DATE_TRUNC('month', CURRENT_DATE) + INTERVAL '1 month'
GROUP BY category
ORDER BY total_spent DESC;


-- name: IncomeByMonthForLastSixMonths :many
SELECT
    TO_CHAR(DATE_TRUNC('month', date), 'YYYY-MM') AS month,
    COALESCE(SUM(amount), 0)::bigint AS total_income
FROM transactions
WHERE user_id = $1
  AND type = 'income'
  AND date >= DATE_TRUNC('month', CURRENT_DATE) - INTERVAL '6 months'
GROUP BY month
ORDER BY month ASC;

-- name: ExpenseByMonthForLastSixMonths :many
SELECT
    TO_CHAR(DATE_TRUNC('month', date), 'YYYY-MM') AS month,
    COALESCE(SUM(amount), 0)::bigint AS total_expense
FROM transactions
WHERE user_id = $1
  AND type = 'expense'
  AND date >= DATE_TRUNC('month', CURRENT_DATE) - INTERVAL '6 months'
GROUP BY month
ORDER BY month ASC;