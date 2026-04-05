-- +goose Up
ALTER TABLE acl_name
    ADD COLUMN IF NOT EXISTS is_deleted BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE IF NOT EXISTS nursery (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    is_confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    confirmed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS invest_nursery (
    id BIGSERIAL PRIMARY KEY,
    nursery_id BIGINT NOT NULL REFERENCES nursery(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    money BIGINT NOT NULL CHECK (money >= 0),
    is_confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    confirmed_at TIMESTAMPTZ
);

INSERT INTO acl_name (name, is_deleted)
VALUES
    ('Просмотр acl_name', FALSE),
    ('Создать запись в acl_name', FALSE),
    ('Удалить запись из acl_name', FALSE),
    ('Подтверждение питомника', FALSE)
ON CONFLICT (name) DO NOTHING;

-- +goose Down
DELETE FROM acl_name
WHERE name IN (
    'Просмотр acl_name',
    'Создать запись в acl_name',
    'Удалить запись из acl_name',
    'Подтверждение питомника'
);

DROP TABLE IF EXISTS invest_nursery;
DROP TABLE IF EXISTS nursery;
ALTER TABLE acl_name DROP COLUMN IF EXISTS is_deleted;
