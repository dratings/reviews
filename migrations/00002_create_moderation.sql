-- +goose Up
CREATE TABLE moderation (
    id           UUID PRIMARY KEY,
    driver_id    UUID        NOT NULL,
    moderator_id UUID        NOT NULL,
    is_blocked   BOOLEAN     NOT NULL,
    reason       TEXT        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE moderation;
