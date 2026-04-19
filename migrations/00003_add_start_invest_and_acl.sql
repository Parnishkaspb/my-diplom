-- +goose Up
ALTER TABLE nursery
    ADD COLUMN IF NOT EXISTS start_invest BOOLEAN NOT NULL DEFAULT FALSE;

INSERT INTO acl_name (name, is_deleted)
VALUES ('Может начать инвестирование', FALSE)
ON CONFLICT (name) DO NOTHING;

-- +goose Down
DELETE FROM acl_name
WHERE name = 'Может начать инвестирование';

ALTER TABLE nursery
    DROP COLUMN IF EXISTS start_invest;
