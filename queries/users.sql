
-- name: GetUserByEmail :one

SELECT
    id::text AS id,
    email,
    role,
    password_hash,
    created_at,
    updated_at
FROM users
WHERE LOWER(email) = LOWER(sqlc.arg(email))
    LIMIT 1;

-- name: GetUserByID :one
SELECT
    id::text AS id,
    email,
    role,
    password_hash,
    created_at,
    updated_at
FROM users
WHERE id = sqlc.arg(id)::uuid
LIMIT 1;


-- name: CreateUser :one

INSERT INTO users (
    email,
    password_hash
)
VALUES (
           sqlc.arg(email),
           sqlc.arg(password_hash)
       )
    RETURNING
    id::text AS id,
    email,
    role,
    created_at,
    updated_at;

-- name: UpdateUserEmail :one
UPDATE users
SET email = sqlc.arg(email),
    updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid
RETURNING
    id::text AS id,
    email,
    role,
    password_hash,
    created_at,
    updated_at;

-- name: GetUserRoleByID :one
SELECT role
FROM users
WHERE id = sqlc.arg(id)::uuid
LIMIT 1;

-- name: UpdateUserPassword :execrows
UPDATE users
SET password_hash = sqlc.arg(password_hash),
    updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid;
