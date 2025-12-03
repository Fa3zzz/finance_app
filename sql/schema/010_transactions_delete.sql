-- +goose Up
ALTER TABLE transactions ADD COLUMN deleted_at TIMESTAMPTZ;
-- +goose Down
ALTER TABLE transactions DROP COLUMN IF EXISTS deleted_at;