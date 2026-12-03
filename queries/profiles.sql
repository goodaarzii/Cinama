-- name: ListProfilesByUserID :many
SELECT
    id::text AS id,
    user_id::text AS user_id,
    name,
    created_at,
    updated_at
FROM profiles
WHERE user_id = sqlc.arg(user_id)::uuid
ORDER BY created_at, id;

-- name: GetProfileByID :one
SELECT
    id::text AS id,
    user_id::text AS user_id,
    name,
    created_at,
    updated_at
FROM profiles
WHERE id = sqlc.arg(id)::uuid
  AND user_id = sqlc.arg(user_id)::uuid
LIMIT 1;

-- name: CreateProfile :one
INSERT INTO profiles (user_id, name)
VALUES (sqlc.arg(user_id)::uuid, sqlc.arg(name))
RETURNING
    id::text AS id,
    user_id::text AS user_id,
    name,
    created_at,
    updated_at;

-- name: UpdateProfile :one
UPDATE profiles
SET name = sqlc.arg(name),
    updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid
  AND user_id = sqlc.arg(user_id)::uuid
RETURNING
    id::text AS id,
    user_id::text AS user_id,
    name,
    created_at,
    updated_at;

-- name: DeleteProfile :execrows
DELETE FROM profiles
WHERE id = sqlc.arg(id)::uuid
  AND user_id = sqlc.arg(user_id)::uuid;