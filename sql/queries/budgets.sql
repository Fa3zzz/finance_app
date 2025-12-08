-- name: CreateMonthlybBudget :one
INSERT INTO budgets (user_id, category, amount_limit, month, year, created_at)
VALUES ($1, $2, $3, $4, $5, NOW())
RETURNING *;

-- name: ListUserBudgetParams :many
SELECT category, amount_limit, month, year FROM budgets
WHERE user_id = $1;

-- name: UpdateBudgetAmountLimit :one
UPDATE budgets
SET amount_limit = $1
WHERE id = $2 AND user_id = $3
RETURNING *;

-- name: DeleteBudgetByID :exec
DELETE FROM budgets
WHERE id = $1 AND user_id = $2;

-- name: GetBudgetByCategoryForThisMonth :one
SELECT *
FROM budgets
WHERE user_id = $1
  AND category = $2
  AND month = EXTRACT(MONTH FROM CURRENT_DATE)
  AND year  = EXTRACT(YEAR  FROM CURRENT_DATE);