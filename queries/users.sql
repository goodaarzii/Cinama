
-- name: GetUserByEmail :one

SELECT
    id::text AS id,
    email,
    password_hash,
    created_at,
    updated_at
FROM users
WHERE LOWER(email) = LOWER(sqlc.arg(email))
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
    created_at,
    updated_at;
