-- +goose Up
CREATE TABLE merchant_aliases (
    id SERIAL PRIMARY KEY,
    merchant_id INT NOT NULL REFERENCES merchants(id),
    alias TEXT NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE IF EXISTS merchant_aliases;