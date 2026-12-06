-- name: ProfileBelongsToUser :one
SELECT EXISTS (
    SELECT 1
    FROM profiles
    WHERE id = sqlc.arg(profile_id)::uuid
      AND user_id = sqlc.arg(user_id)::uuid
);

-- name: ActiveCatalogTitleExists :one
SELECT EXISTS (
    SELECT 1
    FROM titles
    WHERE id = sqlc.arg(title_id)::uuid
      AND archived_at IS NULL
);

-- name: ListProfileFavorites :many
SELECT
    t.id::text AS id,
    t.title,
    t.type,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = t.id AND ci.image_type = 'poster' AND ci.is_primary LIMIT 1), '')::text AS poster_url,
    f.created_at AS saved_at
FROM profile_favorites AS f
JOIN titles AS t ON t.id = f.title_id
WHERE f.profile_id = sqlc.arg(profile_id)::uuid
  AND t.archived_at IS NULL
ORDER BY f.created_at DESC, t.id ASC;

-- name: AddProfileFavorite :execrows
INSERT INTO profile_favorites (profile_id, title_id)
SELECT p.id, t.id
FROM profiles AS p
JOIN titles AS t ON t.id = sqlc.arg(title_id)::uuid
WHERE p.id = sqlc.arg(profile_id)::uuid
  AND p.user_id = sqlc.arg(user_id)::uuid
  AND t.archived_at IS NULL
ON CONFLICT (profile_id, title_id) DO NOTHING;

-- name: RemoveProfileFavorite :exec
DELETE FROM profile_favorites
WHERE profile_id = sqlc.arg(profile_id)::uuid
  AND title_id = sqlc.arg(title_id)::uuid;

-- name: ListProfileWatchlist :many
SELECT
    t.id::text AS id,
    t.title,
    t.type,
    COALESCE((SELECT ci.url FROM catalog_images AS ci
              WHERE ci.title_id = t.id AND ci.image_type = 'poster' AND ci.is_primary LIMIT 1), '')::text AS poster_url,
    w.created_at AS saved_at
FROM profile_watchlist AS w
JOIN titles AS t ON t.id = w.title_id
WHERE w.profile_id = sqlc.arg(profile_id)::uuid
  AND t.archived_at IS NULL
ORDER BY w.created_at DESC, t.id ASC;

-- name: AddProfileWatchlist :execrows
INSERT INTO profile_watchlist (profile_id, title_id)
SELECT p.id, t.id
FROM profiles AS p
JOIN titles AS t ON t.id = sqlc.arg(title_id)::uuid
WHERE p.id = sqlc.arg(profile_id)::uuid
  AND p.user_id = sqlc.arg(user_id)::uuid
  AND t.archived_at IS NULL
ON CONFLICT (profile_id, title_id) DO NOTHING;

-- name: RemoveProfileWatchlist :exec
DELETE FROM profile_watchlist
WHERE profile_id = sqlc.arg(profile_id)::uuid
  AND title_id = sqlc.arg(title_id)::uuid;