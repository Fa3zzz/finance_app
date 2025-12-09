-- name: ListUserSubscriptions :many
SELECT * FROM subscriptions
WHERE user_id = $1 AND status = 'active'
ORDER BY next_due_date ASC;

-- name: CancelSubscription :one
UPDATE subscriptions
SET status = 'cancelled', cancelled_at = NOW()
WHERE id = $1
RETURNING *;

-- name: CreateSubscription :one
INSERT INTO subscriptions (user_id, merchant_id, amount, interval, last_paid_date, next_due_date, status, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
RETURNING *;

-- name: SubscriptionExists :one
SELECT EXISTS (
    SELECT 1 FROM subscriptions
    WHERE user_id = $1 AND merchant_id = $2
);

-- name: UpdateSubscriptionInterval :one
UPDATE subscriptions
SET interval = $2, next_due_date = $3
WHERE id = $1 AND status = 'active'
RETURNING *;

-- name: GetSubscriptionLastPaidDateAndInterval :one
SELECT last_paid_date, interval FROM subscriptions
WHERE id = $1;


-- name: GetSubscriptionByUserAndMerchant :one
SELECT id
FROM subscriptions
WHERE user_id = $1
  AND merchant_id = $2
  AND status = 'active'
  AND amount = $3
LIMIT 1;


-- name: ActiveSubscriptionsCountAndTotalAmount :one
SELECT COUNT(*) AS total_subscriptions, COALESCE(SUM(amount), 0)::bigint AS total_amount
FROM subscriptions
WHERE user_id = $1 AND status = 'active';