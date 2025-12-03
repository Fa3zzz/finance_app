-- name: CreateBankAccount :one
INSERT INTO bank_accounts (user_id, institution_name, account_type, display_name, currency, balance_cached)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetAllUserBankAccounts :many
SELECT * FROM bank_accounts
WHERE user_id = $1 AND archived_at IS NULL;

-- name: DeleteBankAccountByID :exec
UPDATE bank_accounts
SET archived_at = NOW()
WHERE id = $1 AND user_id = $2;

-- name: UpdateBankAccountBalance :exec
UPDATE bank_accounts
SET balance_cached = $1
WHERE id = $2 AND user_id = $3;

-- name: GetBankAccountBalance :one
SELECT balance_cached FROM bank_accounts
WHERE id = $1 AND user_id = $2 AND archived_at IS NULL;
