-- +goose Up
ALTER TABLE insights
ADD CONSTRAINT unique_user_message_category
UNIQUE (user_id, message, related_category);
-- +goose Down
ALTER TABLE insights
DROP CONSTRAINT unique_user_message_category;
