-- +goose Up
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    surname TEXT NOT NULL,
    patronymic TEXT,
    login VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(64) NOT NULL CHECK (char_length(password) = 64),
    is_admin BOOLEAN NOT NULL DEFAULT FALSE,
    phone VARCHAR(25)
);

CREATE TABLE IF NOT EXISTS acl_name (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS users_permissions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    acl_name_id BIGINT NOT NULL REFERENCES acl_name(id) ON DELETE CASCADE,
    UNIQUE (user_id, acl_name_id)
);

-- +goose Down
DROP TABLE IF EXISTS users_permissions;
DROP TABLE IF EXISTS acl_name;
DROP TABLE IF EXISTS users;
