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
WHERE t.archived_at IS NULL
  AND (sqlc.narg('search')::text IS NULL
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
WHERE t.archived_at IS NULL
  AND (sqlc.narg('search')::text IS NULL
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
  AND archived_at IS NULL
LIMIT 1;

-- name: UpdateCatalogTitle :one
UPDATE titles
SET title = CASE WHEN sqlc.arg(title_set)::boolean THEN sqlc.arg(title)::varchar ELSE title END,
    description = CASE WHEN sqlc.arg(description_set)::boolean THEN sqlc.arg(description)::text ELSE description END,
    release_date = CASE WHEN sqlc.arg(release_date_set)::boolean THEN sqlc.arg(release_date)::date ELSE release_date END,
    runtime_minutes = CASE WHEN sqlc.arg(runtime_minutes_set)::boolean THEN sqlc.narg(runtime_minutes)::integer ELSE runtime_minutes END,
    maturity_rating = CASE WHEN sqlc.arg(maturity_rating_set)::boolean THEN sqlc.narg(maturity_rating)::varchar ELSE maturity_rating END,
    poster_url = CASE WHEN sqlc.arg(poster_url_set)::boolean THEN sqlc.narg(poster_url)::text ELSE poster_url END,
    backdrop_url = CASE WHEN sqlc.arg(backdrop_url_set)::boolean THEN sqlc.narg(backdrop_url)::text ELSE backdrop_url END,
    archived_at = CASE
        WHEN sqlc.arg(archived_set)::boolean AND sqlc.arg(archived)::boolean THEN COALESCE(archived_at, NOW())
        WHEN sqlc.arg(archived_set)::boolean THEN NULL
        ELSE archived_at
    END,
    updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid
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
    updated_at,
    archived_at;

-- name: DeleteCatalogTitleGenres :exec
DELETE FROM title_genres WHERE title_id = sqlc.arg(title_id)::uuid;

-- name: DeleteCatalogTitleCast :exec
DELETE FROM title_cast WHERE title_id = sqlc.arg(title_id)::uuid;

-- name: ArchiveCatalogTitle :execrows
UPDATE titles SET archived_at = COALESCE(archived_at, NOW()), updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid;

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

-- name: GetCatalogGenreByID :one
SELECT id::text AS id, name, slug
FROM genres
WHERE id = sqlc.arg(id)::uuid
LIMIT 1;

-- name: UpdateCatalogGenre :one
UPDATE genres
SET name = CASE WHEN sqlc.arg(name_set)::boolean THEN sqlc.arg(name)::varchar ELSE name END,
    slug = CASE WHEN sqlc.arg(slug_set)::boolean THEN sqlc.arg(slug)::varchar ELSE slug END
WHERE id = sqlc.arg(id)::uuid
RETURNING id::text AS id, name, slug;

-- name: DeleteCatalogGenre :execrows
DELETE FROM genres AS g
WHERE g.id = sqlc.arg(id)::uuid
  AND NOT EXISTS (SELECT 1 FROM title_genres AS tg WHERE tg.genre_id = g.id);

-- name: CreateCatalogPerson :one
INSERT INTO people (name, biography, profile_image_url)
VALUES (
    sqlc.arg(name)::varchar,
    sqlc.arg(biography)::text,
    sqlc.narg(profile_image_url)::text
)
RETURNING id::text AS id, name, biography, profile_image_url;

-- name: UpdateCatalogPerson :one
UPDATE people
SET name = CASE WHEN sqlc.arg(name_set)::boolean THEN sqlc.arg(name)::varchar ELSE name END,
    biography = CASE WHEN sqlc.arg(biography_set)::boolean THEN sqlc.arg(biography)::text ELSE biography END,
    profile_image_url = CASE WHEN sqlc.arg(profile_image_url_set)::boolean THEN sqlc.narg(profile_image_url)::text ELSE profile_image_url END,
    updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid
RETURNING id::text AS id, name, biography, profile_image_url;

-- name: DeleteCatalogPerson :execrows
DELETE FROM people AS p
WHERE p.id = sqlc.arg(id)::uuid
  AND NOT EXISTS (SELECT 1 FROM title_cast AS tc WHERE tc.person_id = p.id);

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
  AND archived_at IS NULL
  AND EXISTS (SELECT 1 FROM titles AS t WHERE t.id = title_id AND t.archived_at IS NULL)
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
  AND archived_at IS NULL
  AND EXISTS (SELECT 1 FROM titles AS t WHERE t.id = seasons.title_id AND t.archived_at IS NULL)
LIMIT 1;

-- name: UpdateCatalogSeason :one
UPDATE seasons
SET season_number = CASE WHEN sqlc.arg(season_number_set)::boolean THEN sqlc.arg(season_number)::integer ELSE season_number END,
    name = CASE WHEN sqlc.arg(name_set)::boolean THEN sqlc.arg(name)::varchar ELSE name END,
    release_date = CASE WHEN sqlc.arg(release_date_set)::boolean THEN sqlc.narg(release_date)::date ELSE release_date END,
    archived_at = CASE
        WHEN sqlc.arg(archived_set)::boolean AND sqlc.arg(archived)::boolean THEN COALESCE(archived_at, NOW())
        WHEN sqlc.arg(archived_set)::boolean THEN NULL
        ELSE archived_at
    END,
    updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid
RETURNING
    id::text AS id,
    title_id::text AS title_id,
    season_number,
    name,
    release_date,
    created_at,
    updated_at,
    archived_at;

-- name: ArchiveCatalogSeason :execrows
UPDATE seasons SET archived_at = COALESCE(archived_at, NOW()), updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid;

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
  AND archived_at IS NULL
  AND EXISTS (
      SELECT 1
      FROM seasons AS s
      JOIN titles AS t ON t.id = s.title_id
      WHERE s.id = season_id
        AND s.archived_at IS NULL
        AND t.archived_at IS NULL
  )
ORDER BY episode_number, id;

-- name: UpdateCatalogEpisode :one
UPDATE episodes
SET episode_number = CASE WHEN sqlc.arg(episode_number_set)::boolean THEN sqlc.arg(episode_number)::integer ELSE episode_number END,
    title = CASE WHEN sqlc.arg(title_set)::boolean THEN sqlc.arg(title)::varchar ELSE title END,
    description = CASE WHEN sqlc.arg(description_set)::boolean THEN sqlc.arg(description)::text ELSE description END,
    release_date = CASE WHEN sqlc.arg(release_date_set)::boolean THEN sqlc.narg(release_date)::date ELSE release_date END,
    runtime_minutes = CASE WHEN sqlc.arg(runtime_minutes_set)::boolean THEN sqlc.narg(runtime_minutes)::integer ELSE runtime_minutes END,
    archived_at = CASE
        WHEN sqlc.arg(archived_set)::boolean AND sqlc.arg(archived)::boolean THEN COALESCE(archived_at, NOW())
        WHEN sqlc.arg(archived_set)::boolean THEN NULL
        ELSE archived_at
    END,
    updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid
RETURNING
    id::text AS id,
    season_id::text AS season_id,
    episode_number,
    title,
    description,
    release_date,
    runtime_minutes,
    created_at,
    updated_at,
    archived_at;

-- name: ArchiveCatalogEpisode :execrows
UPDATE episodes SET archived_at = COALESCE(archived_at, NOW()), updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid;