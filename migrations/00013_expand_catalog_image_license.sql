-- +goose Up

ALTER TABLE catalog_images ALTER COLUMN license TYPE TEXT;

-- +goose Down

ALTER TABLE catalog_images ALTER COLUMN license TYPE VARCHAR(128);