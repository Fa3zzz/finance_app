-- +goose Up
ALTER TABLE subsscriptions RENAME TO subscriptions;
-- +goose Down
ALTER TABLE subscriptions RENAME TO subsscriptions;