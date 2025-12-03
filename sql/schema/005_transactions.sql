-- +goose Up
CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    account_id INT NOT NULL REFERENCES bank_accounts(id),
    user_id INT NOT NULL REFERENCES users(id),
    merchant_raw VARCHAR(255) NOT NULL,
    merchant_normalized_id INT REFERENCES merchants(id),
    description TEXT,
    amount NUMERIC(12, 2) NOT NULL,
    type VARCHAR(50) NOT NULL,
    category VARCHAR(100),
    date TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    is_subscription_candidate BOOLEAN DEFAULT FALSE
);

-- +goose Down
DROP TABLE IF EXISTS transactions;