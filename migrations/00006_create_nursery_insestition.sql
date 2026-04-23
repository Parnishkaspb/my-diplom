-- +goose Up
CREATE TABLE IF NOT EXISTS nursery_insestition (
    id BIGSERIAL PRIMARY KEY,
    nursery_id BIGINT NOT NULL REFERENCES nursery(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    percent_id BIGINT NOT NULL REFERENCES nursery_percent(id) ON DELETE RESTRICT,
    money_start BIGINT NOT NULL CHECK (money_start >= 0),
    money_end BIGINT NOT NULL CHECK (money_end >= 0),
    start_investition DATE NOT NULL,
    end_investition DATE NOT NULL,
    is_confirmed BOOLEAN NOT NULL DEFAULT FALSE
);

-- +goose Down
DROP TABLE IF EXISTS nursery_insestition;
