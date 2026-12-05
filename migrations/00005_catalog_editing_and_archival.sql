-- +goose Up

ALTER TABLE titles ADD COLUMN archived_at TIMESTAMPTZ;
ALTER TABLE seasons ADD COLUMN archived_at TIMESTAMPTZ;
ALTER TABLE episodes ADD COLUMN archived_at TIMESTAMPTZ;

CREATE INDEX titles_active_release_date_idx ON titles (release_date DESC, id) WHERE archived_at IS NULL;
CREATE INDEX seasons_active_title_number_idx ON seasons (title_id, season_number, id) WHERE archived_at IS NULL;
CREATE INDEX episodes_active_season_number_idx ON episodes (season_id, episode_number, id) WHERE archived_at IS NULL;

ALTER TABLE title_genres DROP CONSTRAINT title_genres_genre_id_fkey;
ALTER TABLE title_genres ADD CONSTRAINT title_genres_genre_id_fkey
    FOREIGN KEY (genre_id) REFERENCES genres(id) ON DELETE RESTRICT;

ALTER TABLE title_cast DROP CONSTRAINT title_cast_person_id_fkey;
ALTER TABLE title_cast ADD CONSTRAINT title_cast_person_id_fkey
    FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE RESTRICT;

-- +goose Down

ALTER TABLE title_cast DROP CONSTRAINT title_cast_person_id_fkey;
ALTER TABLE title_cast ADD CONSTRAINT title_cast_person_id_fkey
    FOREIGN KEY (person_id) REFERENCES people(id) ON DELETE CASCADE;

ALTER TABLE title_genres DROP CONSTRAINT title_genres_genre_id_fkey;
ALTER TABLE title_genres ADD CONSTRAINT title_genres_genre_id_fkey
    FOREIGN KEY (genre_id) REFERENCES genres(id) ON DELETE CASCADE;

DROP INDEX episodes_active_season_number_idx;
DROP INDEX seasons_active_title_number_idx;
DROP INDEX titles_active_release_date_idx;

ALTER TABLE episodes DROP COLUMN archived_at;
ALTER TABLE seasons DROP COLUMN archived_at;
ALTER TABLE titles DROP COLUMN archived_at;