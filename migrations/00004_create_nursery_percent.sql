-- +goose Up
CREATE TABLE IF NOT EXISTS nursery_percent (
    id BIGSERIAL PRIMARY KEY,
    nursery_id BIGINT NOT NULL REFERENCES nursery(id) ON DELETE CASCADE,
    percent INT NOT NULL CHECK (percent >= 1 AND percent <= 100),
    months INT NOT NULL,
    deleted BOOLEAN NOT NULL DEFAULT FALSE
);

-- +goose Down
DROP TABLE IF EXISTS nursery_percent;
