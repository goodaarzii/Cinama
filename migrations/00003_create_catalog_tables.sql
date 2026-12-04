-- +goose Up

CREATE TABLE titles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type VARCHAR(16) NOT NULL CHECK (type IN ('movie', 'series')),
    title VARCHAR(255) NOT NULL CHECK (char_length(btrim(title)) > 0),
    description TEXT NOT NULL DEFAULT '',
    release_date DATE NOT NULL,
    runtime_minutes INTEGER,
    maturity_rating VARCHAR(20),
    poster_url TEXT,
    backdrop_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT titles_runtime_positive CHECK (runtime_minutes IS NULL OR runtime_minutes > 0)
);

CREATE INDEX titles_release_date_idx ON titles (release_date DESC, id);
CREATE INDEX titles_type_release_date_idx ON titles (type, release_date DESC, id);
CREATE INDEX titles_title_lower_idx ON titles (LOWER(title));

CREATE TABLE genres (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(80) NOT NULL CHECK (char_length(btrim(name)) > 0),
    slug VARCHAR(100) NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX genres_name_lower_idx ON genres (LOWER(name));

CREATE TABLE title_genres (
    title_id UUID NOT NULL REFERENCES titles(id) ON DELETE CASCADE,
    genre_id UUID NOT NULL REFERENCES genres(id) ON DELETE CASCADE,
    PRIMARY KEY (title_id, genre_id)
);

CREATE INDEX title_genres_genre_title_idx ON title_genres (genre_id, title_id);

CREATE TABLE people (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL CHECK (char_length(btrim(name)) > 0),
    biography TEXT NOT NULL DEFAULT '',
    profile_image_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX people_name_lower_idx ON people (LOWER(name));

CREATE TABLE title_cast (
    title_id UUID NOT NULL REFERENCES titles(id) ON DELETE CASCADE,
    person_id UUID NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    role VARCHAR(32) NOT NULL DEFAULT 'cast' CHECK (char_length(btrim(role)) > 0),
    character_name VARCHAR(255),
    billing_order INTEGER NOT NULL DEFAULT 0 CHECK (billing_order >= 0),
    PRIMARY KEY (title_id, person_id, role)
);

CREATE INDEX title_cast_person_idx ON title_cast (person_id, title_id);
CREATE INDEX title_cast_title_billing_idx ON title_cast (title_id, billing_order, person_id);

CREATE TABLE seasons (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title_id UUID NOT NULL REFERENCES titles(id) ON DELETE CASCADE,
    season_number INTEGER NOT NULL CHECK (season_number > 0),
    name VARCHAR(255) NOT NULL CHECK (char_length(btrim(name)) > 0),
    release_date DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (title_id, season_number)
);

CREATE TABLE episodes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    season_id UUID NOT NULL REFERENCES seasons(id) ON DELETE CASCADE,
    episode_number INTEGER NOT NULL CHECK (episode_number > 0),
    title VARCHAR(255) NOT NULL CHECK (char_length(btrim(title)) > 0),
    description TEXT NOT NULL DEFAULT '',
    release_date DATE,
    runtime_minutes INTEGER,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT episodes_runtime_positive CHECK (runtime_minutes IS NULL OR runtime_minutes > 0),
    UNIQUE (season_id, episode_number)
);

CREATE INDEX episodes_season_number_idx ON episodes (season_id, episode_number);

-- +goose Down

DROP TABLE episodes;
DROP TABLE seasons;
DROP TABLE title_cast;
DROP TABLE people;
DROP TABLE title_genres;
DROP TABLE genres;
DROP TABLE titles;