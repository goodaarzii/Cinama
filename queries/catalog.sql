-- name: ListCatalogTitles :many
SELECT
    t.id::text AS id,
    t.type,
    t.title,
    t.description,
    t.release_date,
    t.runtime_minutes,
    t.maturity_rating,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = t.id AND ci.image_type = 'poster' AND ci.is_primary LIMIT 1), '')::text AS poster_url,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = t.id AND ci.image_type = 'backdrop' AND ci.is_primary LIMIT 1), '')::text AS backdrop_url,
    t.is_featured,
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
    CASE WHEN sqlc.arg(sort_by)::text = 'created_at' AND sqlc.arg(sort_order)::text = 'asc' THEN t.created_at END ASC,
    CASE WHEN sqlc.arg(sort_by)::text = 'created_at' AND sqlc.arg(sort_order)::text = 'desc' THEN t.created_at END DESC,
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

-- name: ListFeaturedCatalogTitles :many
SELECT
    t.id::text AS id,
    t.type,
    t.title,
    t.description,
    t.release_date,
    t.runtime_minutes,
    t.maturity_rating,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = t.id AND ci.image_type = 'poster' AND ci.is_primary LIMIT 1), '')::text AS poster_url,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = t.id AND ci.image_type = 'backdrop' AND ci.is_primary LIMIT 1), '')::text AS backdrop_url,
    t.is_featured,
    t.created_at,
    t.updated_at
FROM titles AS t
WHERE t.is_featured = TRUE
  AND t.archived_at IS NULL
ORDER BY t.updated_at DESC, t.release_date DESC, t.id
LIMIT sqlc.arg(max_results)::integer;

-- name: GetCatalogTitleByID :one
SELECT
    id::text AS id,
    type,
    title,
    description,
    release_date,
    runtime_minutes,
    maturity_rating,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = titles.id AND ci.image_type = 'poster' AND ci.is_primary LIMIT 1), '')::text AS poster_url,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = titles.id AND ci.image_type = 'backdrop' AND ci.is_primary LIMIT 1), '')::text AS backdrop_url,
    is_featured,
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
    video_url = CASE WHEN sqlc.arg(video_url_set)::boolean THEN sqlc.narg(video_url)::text ELSE video_url END,
    is_featured = CASE WHEN sqlc.arg(is_featured_set)::boolean THEN sqlc.arg(is_featured)::boolean ELSE is_featured END,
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
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = titles.id AND ci.image_type = 'poster' AND ci.is_primary LIMIT 1), '')::text AS poster_url,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = titles.id AND ci.image_type = 'backdrop' AND ci.is_primary LIMIT 1), '')::text AS backdrop_url,
    video_url,
    is_featured,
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
    video_url,
    is_featured
)
VALUES (
    sqlc.arg(content_type)::varchar,
    sqlc.arg(title)::varchar,
    sqlc.arg(description)::text,
    sqlc.arg(release_date)::date,
    sqlc.narg(runtime_minutes)::integer,
    sqlc.narg(maturity_rating)::varchar,
    sqlc.narg(video_url)::text,
    sqlc.arg(is_featured)::boolean
)
RETURNING
    id::text AS id,
    type,
    title,
    description,
    release_date,
    runtime_minutes,
    maturity_rating,
    video_url,
    is_featured,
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
INSERT INTO people (name, biography)
VALUES (sqlc.arg(name)::varchar, sqlc.arg(biography)::text)
RETURNING id::text AS id, name, biography;

-- name: UpdateCatalogPerson :one
UPDATE people
SET name = CASE WHEN sqlc.arg(name_set)::boolean THEN sqlc.arg(name)::varchar ELSE name END,
    biography = CASE WHEN sqlc.arg(biography_set)::boolean THEN sqlc.arg(biography)::text ELSE biography END,
    updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid
RETURNING id::text AS id, name, biography,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.person_id = people.id AND ci.image_type = 'profile' AND ci.is_primary LIMIT 1), '')::text AS profile_image_url;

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
INSERT INTO episodes (season_id, episode_number, title, description, release_date, runtime_minutes, video_url)
VALUES (
    sqlc.arg(season_id)::uuid,
    sqlc.arg(episode_number)::integer,
    sqlc.arg(title)::varchar,
    sqlc.arg(description)::text,
    sqlc.narg(release_date)::date,
    sqlc.narg(runtime_minutes)::integer,
    sqlc.narg(video_url)::text
)
RETURNING
    id::text AS id,
    season_id::text AS season_id,
    episode_number,
    title,
    description,
    release_date,
    runtime_minutes,
    video_url,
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
SELECT p.id::text AS id, p.name, p.biography,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.person_id = p.id AND ci.image_type = 'profile' AND ci.is_primary LIMIT 1), '')::text AS profile_image_url
FROM people AS p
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
SELECT p.id::text AS id, p.name, p.biography,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.person_id = p.id AND ci.image_type = 'profile' AND ci.is_primary LIMIT 1), '')::text AS profile_image_url
FROM people AS p
WHERE p.id = sqlc.arg(id)::uuid
LIMIT 1;

-- name: ListCatalogPersonCredits :many
SELECT
    t.id::text AS id,
    t.type,
    t.title,
    t.description,
    t.release_date,
    t.runtime_minutes,
    t.maturity_rating,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = t.id AND ci.image_type = 'poster' AND ci.is_primary LIMIT 1), '')::text AS poster_url,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = t.id AND ci.image_type = 'backdrop' AND ci.is_primary LIMIT 1), '')::text AS backdrop_url,
    t.is_featured,
    t.created_at,
    t.updated_at,
    tc.role,
    tc.character_name
FROM title_cast AS tc
JOIN titles AS t ON t.id = tc.title_id
WHERE tc.person_id = sqlc.arg(person_id)::uuid
  AND t.archived_at IS NULL
ORDER BY t.release_date DESC, LOWER(t.title), tc.role, t.id;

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
    video_url = CASE WHEN sqlc.arg(video_url_set)::boolean THEN sqlc.narg(video_url)::text ELSE video_url END,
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
    video_url,
    created_at,
    updated_at,
    archived_at;

-- name: ArchiveCatalogEpisode :execrows
UPDATE episodes SET archived_at = COALESCE(archived_at, NOW()), updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid;

-- name: ListAdminCatalogTitles :many
SELECT
    t.id::text AS id,
    t.type,
    t.title,
    t.description,
    t.release_date,
    t.runtime_minutes,
    t.maturity_rating,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = t.id AND ci.image_type = 'poster' AND ci.is_primary LIMIT 1), '')::text AS poster_url,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = t.id AND ci.image_type = 'backdrop' AND ci.is_primary LIMIT 1), '')::text AS backdrop_url,
    t.video_url,
    t.is_featured,
    t.created_at,
    t.updated_at,
    t.archived_at
FROM titles AS t
WHERE (sqlc.narg('search')::text IS NULL
       OR t.title ILIKE '%' || sqlc.narg('search')::text || '%'
       OR t.description ILIKE '%' || sqlc.narg('search')::text || '%')
  AND (sqlc.narg('content_type')::text IS NULL OR t.type = sqlc.narg('content_type')::text)
  AND (sqlc.arg('include_archived')::boolean OR t.archived_at IS NULL)
ORDER BY LOWER(t.title), t.id
LIMIT sqlc.arg(page_size)::integer
OFFSET sqlc.arg(page_offset)::bigint;

-- name: CountAdminCatalogTitles :one
SELECT COUNT(*)::bigint
FROM titles AS t
WHERE (sqlc.narg('search')::text IS NULL
       OR t.title ILIKE '%' || sqlc.narg('search')::text || '%'
       OR t.description ILIKE '%' || sqlc.narg('search')::text || '%')
  AND (sqlc.narg('content_type')::text IS NULL OR t.type = sqlc.narg('content_type')::text)
  AND (sqlc.arg('include_archived')::boolean OR t.archived_at IS NULL);

-- name: GetAdminCatalogTitleByID :one
SELECT
    t.id::text AS id,
    t.type,
    t.title,
    t.description,
    t.release_date,
    t.runtime_minutes,
    t.maturity_rating,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = t.id AND ci.image_type = 'poster' AND ci.is_primary LIMIT 1), '')::text AS poster_url,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = t.id AND ci.image_type = 'backdrop' AND ci.is_primary LIMIT 1), '')::text AS backdrop_url,
    t.video_url,
    t.is_featured,
    t.created_at,
    t.updated_at,
    t.archived_at
FROM titles AS t
WHERE t.id = sqlc.arg(id)::uuid
LIMIT 1;

-- name: ListAdminSeasonsByTitleID :many
SELECT
    s.id::text AS id,
    s.title_id::text AS title_id,
    s.season_number,
    s.name,
    s.release_date,
    s.created_at,
    s.updated_at,
    s.archived_at
FROM seasons AS s
WHERE s.title_id = sqlc.arg(title_id)::uuid
  AND (sqlc.arg(include_archived)::boolean OR s.archived_at IS NULL)
ORDER BY s.season_number, s.id;

-- name: GetAdminSeasonByID :one
SELECT
    s.id::text AS id,
    s.title_id::text AS title_id,
    s.season_number,
    s.name,
    s.release_date,
    s.created_at,
    s.updated_at,
    s.archived_at
FROM seasons AS s
WHERE s.id = sqlc.arg(id)::uuid
LIMIT 1;

-- name: ListAdminEpisodesBySeasonID :many
SELECT
    e.id::text AS id,
    e.season_id::text AS season_id,
    e.episode_number,
    e.title,
    e.description,
    e.release_date,
    e.runtime_minutes,
    e.video_url,
    e.created_at,
    e.updated_at,
    e.archived_at
FROM episodes AS e
WHERE e.season_id = sqlc.arg(season_id)::uuid
  AND (sqlc.arg(include_archived)::boolean OR e.archived_at IS NULL)
ORDER BY e.episode_number, e.id;

-- name: CatalogImageOwnerVisible :one
SELECT CASE sqlc.arg(owner_type)::text
    WHEN 'title' THEN EXISTS (
        SELECT 1 FROM titles WHERE id = sqlc.arg(owner_id)::uuid AND archived_at IS NULL
    )
    WHEN 'person' THEN EXISTS (
        SELECT 1 FROM people WHERE id = sqlc.arg(owner_id)::uuid
    )
    WHEN 'season' THEN EXISTS (
        SELECT 1 FROM seasons AS s
        JOIN titles AS t ON t.id = s.title_id
        WHERE s.id = sqlc.arg(owner_id)::uuid AND s.archived_at IS NULL AND t.archived_at IS NULL
    )
    WHEN 'episode' THEN EXISTS (
        SELECT 1 FROM episodes AS e
        JOIN seasons AS s ON s.id = e.season_id
        JOIN titles AS t ON t.id = s.title_id
        WHERE e.id = sqlc.arg(owner_id)::uuid AND e.archived_at IS NULL
          AND s.archived_at IS NULL AND t.archived_at IS NULL
    )
    ELSE FALSE
END AS is_visible;

-- name: ListCatalogImagesByOwner :many
SELECT
    id::text AS id,
    image_type,
    url,
    alt_text,
    attribution,
    source_url,
    license,
    sort_order,
    is_primary,
    created_at,
    updated_at
FROM catalog_images
WHERE (
       (sqlc.arg(owner_type)::text = 'title' AND title_id = sqlc.arg(owner_id)::uuid)
    OR (sqlc.arg(owner_type)::text = 'person' AND person_id = sqlc.arg(owner_id)::uuid)
    OR (sqlc.arg(owner_type)::text = 'season' AND season_id = sqlc.arg(owner_id)::uuid)
    OR (sqlc.arg(owner_type)::text = 'episode' AND episode_id = sqlc.arg(owner_id)::uuid)
)
  AND CASE sqlc.arg(owner_type)::text
      WHEN 'title' THEN EXISTS (
          SELECT 1 FROM titles WHERE id = sqlc.arg(owner_id)::uuid AND archived_at IS NULL
      )
      WHEN 'person' THEN EXISTS (
          SELECT 1 FROM people WHERE id = sqlc.arg(owner_id)::uuid
      )
      WHEN 'season' THEN EXISTS (
          SELECT 1 FROM seasons AS s
          JOIN titles AS t ON t.id = s.title_id
          WHERE s.id = sqlc.arg(owner_id)::uuid AND s.archived_at IS NULL AND t.archived_at IS NULL
      )
      WHEN 'episode' THEN EXISTS (
          SELECT 1 FROM episodes AS e
          JOIN seasons AS s ON s.id = e.season_id
          JOIN titles AS t ON t.id = s.title_id
          WHERE e.id = sqlc.arg(owner_id)::uuid AND e.archived_at IS NULL
            AND s.archived_at IS NULL AND t.archived_at IS NULL
      )
      ELSE FALSE
  END
ORDER BY image_type, is_primary DESC, sort_order, created_at, id;

-- name: CreateCatalogImage :one
INSERT INTO catalog_images (
    title_id, person_id, season_id, episode_id,
    image_type, url, alt_text, attribution, source_url, license, sort_order, is_primary
)
VALUES (
    CASE WHEN sqlc.arg(owner_type)::text = 'title' THEN sqlc.arg(owner_id)::uuid END,
    CASE WHEN sqlc.arg(owner_type)::text = 'person' THEN sqlc.arg(owner_id)::uuid END,
    CASE WHEN sqlc.arg(owner_type)::text = 'season' THEN sqlc.arg(owner_id)::uuid END,
    CASE WHEN sqlc.arg(owner_type)::text = 'episode' THEN sqlc.arg(owner_id)::uuid END,
    sqlc.arg(image_type)::varchar,
    sqlc.arg(url)::text,
    sqlc.arg(alt_text)::varchar,
    sqlc.arg(attribution)::varchar,
    sqlc.arg(source_url)::text,
    sqlc.arg(license)::varchar,
    sqlc.arg(sort_order)::integer,
    sqlc.arg(is_primary)::boolean
)
RETURNING
    id::text AS id,
    image_type,
    url,
    alt_text,
    attribution,
    source_url,
    license,
    sort_order,
    is_primary,
    created_at,
    updated_at;

-- name: UpdateCatalogImage :one
UPDATE catalog_images
SET url = CASE WHEN sqlc.arg(url_set)::boolean THEN sqlc.arg(url)::text ELSE url END,
    alt_text = CASE WHEN sqlc.arg(alt_text_set)::boolean THEN sqlc.arg(alt_text)::varchar ELSE alt_text END,
    attribution = CASE WHEN sqlc.arg(attribution_set)::boolean THEN sqlc.arg(attribution)::varchar ELSE attribution END,
    source_url = CASE WHEN sqlc.arg(source_url_set)::boolean THEN sqlc.arg(source_url)::text ELSE source_url END,
    license = CASE WHEN sqlc.arg(license_set)::boolean THEN sqlc.arg(license)::varchar ELSE license END,
    sort_order = CASE WHEN sqlc.arg(sort_order_set)::boolean THEN sqlc.arg(sort_order)::integer ELSE sort_order END,
    is_primary = CASE WHEN sqlc.arg(is_primary_set)::boolean THEN sqlc.arg(is_primary)::boolean ELSE is_primary END,
    updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid
RETURNING
    id::text AS id,
    CASE
        WHEN title_id IS NOT NULL THEN 'title'
        WHEN person_id IS NOT NULL THEN 'person'
        WHEN season_id IS NOT NULL THEN 'season'
        ELSE 'episode'
    END::text AS owner_type,
    COALESCE(title_id, person_id, season_id, episode_id)::text AS owner_id,
    image_type,
    url,
    alt_text,
    attribution,
    source_url,
    license,
    sort_order,
    is_primary,
    created_at,
    updated_at;

-- name: DeleteCatalogImage :execrows
DELETE FROM catalog_images WHERE id = sqlc.arg(id)::uuid;