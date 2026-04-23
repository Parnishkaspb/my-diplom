-- +goose Up
INSERT INTO acl_name (name, is_deleted)
VALUES ('Подтвердить инвестирование', FALSE)
ON CONFLICT (name) DO NOTHING;

-- +goose Down
DELETE FROM acl_name
WHERE name = 'Подтвердить инвестирование';
