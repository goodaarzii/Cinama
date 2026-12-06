-- +goose Up

ALTER TABLE titles ADD COLUMN video_url TEXT;
ALTER TABLE episodes ADD COLUMN video_url TEXT;
ALTER TABLE titles ADD CONSTRAINT titles_video_url_movie_only CHECK (type = 'movie' OR video_url IS NULL);

-- +goose Down

ALTER TABLE titles DROP CONSTRAINT titles_video_url_movie_only;
ALTER TABLE episodes DROP COLUMN video_url;
ALTER TABLE titles DROP COLUMN video_url;