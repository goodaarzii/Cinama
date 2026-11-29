-- +goose Up

CREATE TABLE users (
                       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                       email TEXT NOT NULL,

                       password_hash TEXT NOT NULL,

                       created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                       updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX users_email_unique_idx
    ON users (LOWER(email));


-- +goose Down

DROP TABLE users;