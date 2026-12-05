-- +goose Up

CREATE TABLE catalog_images (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title_id UUID REFERENCES titles(id) ON DELETE CASCADE,
    person_id UUID REFERENCES people(id) ON DELETE CASCADE,
    season_id UUID REFERENCES seasons(id) ON DELETE CASCADE,
    episode_id UUID REFERENCES episodes(id) ON DELETE CASCADE,
    image_type VARCHAR(20) NOT NULL CHECK (image_type IN ('poster', 'backdrop', 'still', 'profile', 'logo', 'other')),
    url TEXT NOT NULL CHECK (char_length(btrim(url)) > 0),
    alt_text VARCHAR(255) NOT NULL DEFAULT '',
    attribution VARCHAR(500) NOT NULL DEFAULT '',
    source_url TEXT NOT NULL DEFAULT '',
    license VARCHAR(128) NOT NULL DEFAULT '',
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT catalog_images_one_owner CHECK (num_nonnulls(title_id, person_id, season_id, episode_id) = 1),
    CONSTRAINT catalog_images_owner_type_matches CHECK (
        (title_id IS NULL OR image_type IN ('poster', 'backdrop', 'still', 'logo', 'other'))
        AND (person_id IS NULL OR image_type IN ('profile', 'other'))
        AND (season_id IS NULL OR image_type IN ('poster', 'backdrop', 'still', 'other'))
        AND (episode_id IS NULL OR image_type IN ('poster', 'still', 'other'))
    )
);

CREATE INDEX catalog_images_title_idx ON catalog_images (title_id, image_type, is_primary DESC, sort_order, created_at)
    WHERE title_id IS NOT NULL;
CREATE INDEX catalog_images_person_idx ON catalog_images (person_id, image_type, is_primary DESC, sort_order, created_at)
    WHERE person_id IS NOT NULL;
CREATE INDEX catalog_images_season_idx ON catalog_images (season_id, image_type, is_primary DESC, sort_order, created_at)
    WHERE season_id IS NOT NULL;
CREATE INDEX catalog_images_episode_idx ON catalog_images (episode_id, image_type, is_primary DESC, sort_order, created_at)
    WHERE episode_id IS NOT NULL;

CREATE UNIQUE INDEX catalog_images_title_primary_idx ON catalog_images (title_id, image_type)
    WHERE title_id IS NOT NULL AND is_primary;
CREATE UNIQUE INDEX catalog_images_person_primary_idx ON catalog_images (person_id, image_type)
    WHERE person_id IS NOT NULL AND is_primary;
CREATE UNIQUE INDEX catalog_images_season_primary_idx ON catalog_images (season_id, image_type)
    WHERE season_id IS NOT NULL AND is_primary;
CREATE UNIQUE INDEX catalog_images_episode_primary_idx ON catalog_images (episode_id, image_type)
    WHERE episode_id IS NOT NULL AND is_primary;

INSERT INTO catalog_images (title_id, image_type, url, is_primary)
SELECT id, 'poster', poster_url, TRUE FROM titles WHERE poster_url IS NOT NULL
UNION ALL
SELECT id, 'backdrop', backdrop_url, TRUE FROM titles WHERE backdrop_url IS NOT NULL;

INSERT INTO catalog_images (person_id, image_type, url, is_primary)
SELECT id, 'profile', profile_image_url, TRUE FROM people WHERE profile_image_url IS NOT NULL;

-- +goose Down

DROP TABLE catalog_images;