-- +goose Up
CREATE TABLE insights (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id),
    message TEXT NOT NULL,
    severity TEXT NOT NULL,
    type TEXT NOT NULL,
    related_category TEXT,
    related_merchant_id INT REFERENCES merchants(id),
    related_subscription_id INT REFERENCES subsscriptions(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS insights;