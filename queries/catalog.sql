-- name: ListCatalogTitles :many
SELECT
    t.id::text AS id,
    t.type,
    t.title,
    t.description,
    t.release_date,
    t.runtime_minutes,
    t.maturity_rating,
    t.poster_url,
    t.backdrop_url,
    t.created_at,
    t.updated_at
FROM titles AS t
WHERE (sqlc.narg('search')::text IS NULL
       OR t.title ILIKE '%' || sqlc.narg('search')::text || '%'
       OR t.description ILIKE '%' || sqlc.narg('search')::text || '%')
  AND (sqlc.narg('content_type')::text IS NULL OR t.type = sqlc.narg('content_type')::text)
  AND (sqlc.narg('year')::integer IS NULL
       OR EXTRACT(YEAR FROM t.release_date)::integer = sqlc.narg('year')::integer)
  AND (sqlc.narg('genre_slug')::text IS NULL OR EXISTS (
      SELECT 1
      FROM title_genres AS tg
      JOIN genres AS g ON g.id = tg.genre_id
      WHERE tg.title_id = t.id
        AND g.slug = sqlc.narg('genre_slug')::text
  ))
ORDER BY
    CASE WHEN sqlc.arg(sort_by)::text = 'title' AND sqlc.arg(sort_order)::text = 'asc' THEN LOWER(t.title) END ASC,
    CASE WHEN sqlc.arg(sort_by)::text = 'title' AND sqlc.arg(sort_order)::text = 'desc' THEN LOWER(t.title) END DESC,
    CASE WHEN sqlc.arg(sort_by)::text = 'release_date' AND sqlc.arg(sort_order)::text = 'asc' THEN t.release_date END ASC,
    CASE WHEN sqlc.arg(sort_by)::text = 'release_date' AND sqlc.arg(sort_order)::text = 'desc' THEN t.release_date END DESC,
    t.id ASC
LIMIT sqlc.arg(page_size)::integer
OFFSET sqlc.arg(page_offset)::bigint;

-- name: CountCatalogTitles :one
SELECT COUNT(*)::bigint
FROM titles AS t
WHERE (sqlc.narg('search')::text IS NULL
       OR t.title ILIKE '%' || sqlc.narg('search')::text || '%'
       OR t.description ILIKE '%' || sqlc.narg('search')::text || '%')
  AND (sqlc.narg('content_type')::text IS NULL OR t.type = sqlc.narg('content_type')::text)
  AND (sqlc.narg('year')::integer IS NULL
       OR EXTRACT(YEAR FROM t.release_date)::integer = sqlc.narg('year')::integer)
  AND (sqlc.narg('genre_slug')::text IS NULL OR EXISTS (
      SELECT 1
      FROM title_genres AS tg
      JOIN genres AS g ON g.id = tg.genre_id
      WHERE tg.title_id = t.id
        AND g.slug = sqlc.narg('genre_slug')::text
  ));

-- name: GetCatalogTitleByID :one
SELECT
    id::text AS id,
    type,
    title,
    description,
    release_date,
    runtime_minutes,
    maturity_rating,
    poster_url,
    backdrop_url,
    created_at,
    updated_at
FROM titles
WHERE id = sqlc.arg(id)::uuid
LIMIT 1;

-- name: CreateCatalogTitle :one
INSERT INTO titles (
    type,
    title,
    description,
    release_date,
    runtime_minutes,
    maturity_rating,
    poster_url,
    backdrop_url
)
VALUES (
    sqlc.arg(content_type)::varchar,
    sqlc.arg(title)::varchar,
    sqlc.arg(description)::text,
    sqlc.arg(release_date)::date,
    sqlc.narg(runtime_minutes)::integer,
    sqlc.narg(maturity_rating)::varchar,
    sqlc.narg(poster_url)::text,
    sqlc.narg(backdrop_url)::text
)
RETURNING
    id::text AS id,
    type,
    title,
    description,
    release_date,
    runtime_minutes,
    maturity_rating,
    poster_url,
    backdrop_url,
    created_at,
    updated_at;

-- name: AddCatalogTitleGenre :exec
INSERT INTO title_genres (title_id, genre_id)
VALUES (sqlc.arg(title_id)::uuid, sqlc.arg(genre_id)::uuid);

-- name: AddCatalogTitleCast :exec
INSERT INTO title_cast (title_id, person_id, role, character_name, billing_order)
VALUES (
    sqlc.arg(title_id)::uuid,
    sqlc.arg(person_id)::uuid,
    sqlc.arg(role)::varchar,
    sqlc.narg(character_name)::varchar,
    sqlc.arg(billing_order)::integer
);

-- name: CreateCatalogGenre :one
INSERT INTO genres (name, slug)
VALUES (sqlc.arg(name)::varchar, sqlc.arg(slug)::varchar)
RETURNING id::text AS id, name, slug;

-- name: CreateCatalogPerson :one
INSERT INTO people (name, biography, profile_image_url)
VALUES (
    sqlc.arg(name)::varchar,
    sqlc.arg(biography)::text,
    sqlc.narg(profile_image_url)::text
)
RETURNING id::text AS id, name, biography, profile_image_url;

-- name: CreateCatalogSeason :one
INSERT INTO seasons (title_id, season_number, name, release_date)
VALUES (
    sqlc.arg(title_id)::uuid,
    sqlc.arg(season_number)::integer,
    sqlc.arg(name)::varchar,
    sqlc.narg(release_date)::date
)
RETURNING
    id::text AS id,
    title_id::text AS title_id,
    season_number,
    name,
    release_date,
    created_at,
    updated_at;

-- name: CreateCatalogEpisode :one
INSERT INTO episodes (season_id, episode_number, title, description, release_date, runtime_minutes)
VALUES (
    sqlc.arg(season_id)::uuid,
    sqlc.arg(episode_number)::integer,
    sqlc.arg(title)::varchar,
    sqlc.arg(description)::text,
    sqlc.narg(release_date)::date,
    sqlc.narg(runtime_minutes)::integer
)
RETURNING
    id::text AS id,
    season_id::text AS season_id,
    episode_number,
    title,
    description,
    release_date,
    runtime_minutes,
    created_at,
    updated_at;

-- name: ListGenres :many
SELECT id::text AS id, name, slug
FROM genres
ORDER BY name, id;

-- name: ListGenresByTitleID :many
SELECT g.id::text AS id, g.name, g.slug
FROM genres AS g
JOIN title_genres AS tg ON tg.genre_id = g.id
WHERE tg.title_id = sqlc.arg(title_id)::uuid
ORDER BY g.name, g.id;

-- name: ListTitleCast :many
SELECT
    p.id::text AS person_id,
    p.name,
    tc.role,
    tc.character_name,
    tc.billing_order
FROM title_cast AS tc
JOIN people AS p ON p.id = tc.person_id
WHERE tc.title_id = sqlc.arg(title_id)::uuid
ORDER BY tc.billing_order, p.name, tc.role;

-- name: ListCatalogPeople :many
SELECT id::text AS id, name, biography, profile_image_url
FROM people
WHERE (sqlc.narg('search')::text IS NULL
       OR name ILIKE '%' || sqlc.narg('search')::text || '%'
       OR biography ILIKE '%' || sqlc.narg('search')::text || '%')
ORDER BY name, id
LIMIT sqlc.arg(page_size)::integer
OFFSET sqlc.arg(page_offset)::bigint;

-- name: CountCatalogPeople :one
SELECT COUNT(*)::bigint
FROM people
WHERE (sqlc.narg('search')::text IS NULL
       OR name ILIKE '%' || sqlc.narg('search')::text || '%'
       OR biography ILIKE '%' || sqlc.narg('search')::text || '%');

-- name: GetCatalogPersonByID :one
SELECT id::text AS id, name, biography, profile_image_url
FROM people
WHERE id = sqlc.arg(id)::uuid
LIMIT 1;

-- name: ListSeasonsByTitleID :many
SELECT
    id::text AS id,
    title_id::text AS title_id,
    season_number,
    name,
    release_date,
    created_at,
    updated_at
FROM seasons
WHERE title_id = sqlc.arg(title_id)::uuid
ORDER BY season_number, id;

-- name: GetSeasonByID :one
SELECT
    id::text AS id,
    title_id::text AS title_id,
    season_number,
    name,
    release_date,
    created_at,
    updated_at
FROM seasons
WHERE id = sqlc.arg(id)::uuid
LIMIT 1;

-- name: ListEpisodesBySeasonID :many
SELECT
    id::text AS id,
    season_id::text AS season_id,
    episode_number,
    title,
    description,
    release_date,
    runtime_minutes,
    created_at,
    updated_at
FROM episodes
WHERE season_id = sqlc.arg(season_id)::uuid
ORDER BY episode_number, id;