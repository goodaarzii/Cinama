-- +goose Up

CREATE TABLE profile_favorites (
    profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    title_id UUID NOT NULL REFERENCES titles(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (profile_id, title_id)
);

CREATE INDEX profile_favorites_profile_created_idx
    ON profile_favorites (profile_id, created_at DESC, title_id);

CREATE TABLE profile_watchlist (
    profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    title_id UUID NOT NULL REFERENCES titles(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (profile_id, title_id)
);

CREATE INDEX profile_watchlist_profile_created_idx
    ON profile_watchlist (profile_id, created_at DESC, title_id);

-- +goose Down

DROP TABLE profile_watchlist;
DROP TABLE profile_favorites;