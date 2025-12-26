-- +goose Up
CREATE TABLE Users(
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_At TIMESTAMP NOT NULL,
    name TEXT NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE Users;