-- +goose Up

ALTER TABLE users
    ADD COLUMN role VARCHAR(20) NOT NULL DEFAULT 'user',
    ADD CONSTRAINT users_role_valid CHECK (role IN ('user', 'admin'));

-- +goose Down

ALTER TABLE users
    DROP CONSTRAINT users_role_valid,
    DROP COLUMN role;