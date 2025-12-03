-- +goose Up
CREATE TABLE subsscriptions (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id),
    merchant_id INT NOT NULL REFERENCES merchants(id),
    amount NUMERIC(12,2) NOT NULL,
    interval TEXT NOT NULL,
    last_paid_date TIMESTAMPTZ,
    next_due_date TIMESTAMPTZ,
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    cancelled_at TIMESTAMPTZ
);

-- +goose Down
DROP TABLE IF EXISTS subsscriptions;