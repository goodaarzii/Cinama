-- +goose Up

ALTER TABLE titles ADD COLUMN is_featured BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX titles_featured_updated_idx
    ON titles (updated_at DESC, release_date DESC, id)
    WHERE is_featured AND archived_at IS NULL;

-- +goose Down

DROP INDEX titles_featured_updated_idx;
ALTER TABLE titles DROP COLUMN is_featured;