-- +goose Up
CREATE TABLE Posts (
    Id UUID PRIMARY KEY,
    Created_at TIMESTAMP NOT NULL,
    Updated_at TIMESTAMP NOT NULL,
    Title TEXT NOT NULL,
    Url TEXT NOT NULL,
    Description TEXT,
    Published_at TIMESTAMP NOT NULL,
    Feed_id UUID NOT NULL,
    CONSTRAINT Fk_feeds FOREIGN KEY (Feed_id) REFERENCES Feeds (
        Id
    ) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS Posts;
