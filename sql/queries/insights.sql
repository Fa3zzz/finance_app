-- name: CreateInsight :one
INSERT INTO insights (user_id, message, severity, type, related_category, related_merchant_id, related_subscription_id)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetInsightsByUserID :many
SELECT * FROM insights
WHERE user_id = $1
ORDER BY created_at DESC;