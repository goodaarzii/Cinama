-- +goose Up

CREATE TABLE profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT profiles_name_not_blank CHECK (char_length(btrim(name)) > 0)
);

CREATE UNIQUE INDEX profiles_user_name_unique_idx
    ON profiles (user_id, LOWER(name));

-- +goose Down

DROP TABLE profiles;