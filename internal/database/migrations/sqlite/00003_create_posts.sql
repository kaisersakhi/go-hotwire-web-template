-- +goose Up
CREATE TABLE posts (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    author_id    INTEGER   NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title        TEXT      NOT NULL,
    body         TEXT      NOT NULL,
    published_at TIMESTAMP,
    created_at   TIMESTAMP NOT NULL,
    updated_at   TIMESTAMP NOT NULL
);
CREATE INDEX posts_author_id_idx ON posts (author_id);

-- +goose Down
DROP TABLE posts;
