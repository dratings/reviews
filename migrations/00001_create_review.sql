-- +goose Up
CREATE TABLE review (
    id            UUID PRIMARY KEY,
    driver_id     UUID        NOT NULL,
    author_id     UUID        NOT NULL,
    order_id      UUID        NOT NULL,
    rating        SMALLINT    NOT NULL CHECK (rating BETWEEN 1 AND 5),
    text          TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE review;
