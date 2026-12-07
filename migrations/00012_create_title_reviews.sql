-- +goose Up

CREATE TABLE title_reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title_id UUID NOT NULL REFERENCES titles(id) ON DELETE CASCADE,
    profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    rating SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    body TEXT NOT NULL DEFAULT '' CHECK (char_length(body) <= 2000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT title_reviews_profile_title_unique UNIQUE (profile_id, title_id)
);

CREATE INDEX title_reviews_title_created_idx
    ON title_reviews (title_id, created_at DESC, id);

-- +goose Down

DROP TABLE title_reviews;