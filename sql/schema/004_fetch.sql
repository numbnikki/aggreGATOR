-- +goose Up
ALTER TABLE Feeds
ADD last_fetched_at TIMESTAMP;

-- +goose Down
ALTER TABLE Feeds
DROP COLUMN IF EXISTS last_fetched_at;
