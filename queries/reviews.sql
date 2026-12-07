-- name: GetTitleReviewSummary :one
SELECT
    COUNT(*)::bigint AS review_count,
    COALESCE(AVG(rating), 0)::double precision AS average_rating
FROM title_reviews
WHERE title_id = sqlc.arg(title_id)::uuid;

-- name: ListTitleReviews :many
SELECT
    r.id::text AS id,
    r.title_id::text AS title_id,
    r.profile_id::text AS profile_id,
    p.name AS profile_name,
    r.rating,
    r.body,
    r.created_at,
    r.updated_at
FROM title_reviews AS r
JOIN profiles AS p ON p.id = r.profile_id
WHERE r.title_id = sqlc.arg(title_id)::uuid
ORDER BY
    CASE WHEN sqlc.arg(sort)::text = 'highest' THEN r.rating END DESC,
    CASE WHEN sqlc.arg(sort)::text = 'lowest' THEN r.rating END ASC,
    r.created_at DESC,
    r.id
LIMIT sqlc.arg(page_size)::int4
OFFSET sqlc.arg(row_offset)::int8;

-- name: CreateTitleReview :execrows
INSERT INTO title_reviews (title_id, profile_id, rating, body)
SELECT t.id, p.id, sqlc.arg(rating)::smallint, sqlc.arg(body)::text
FROM titles AS t
JOIN profiles AS p ON p.id = sqlc.arg(profile_id)::uuid
WHERE t.id = sqlc.arg(title_id)::uuid
  AND t.archived_at IS NULL
  AND p.user_id = sqlc.arg(user_id)::uuid
ON CONFLICT (profile_id, title_id) DO NOTHING;

-- name: GetTitleReviewByProfile :one
SELECT
    r.id::text AS id,
    r.title_id::text AS title_id,
    r.profile_id::text AS profile_id,
    p.name AS profile_name,
    r.rating,
    r.body,
    r.created_at,
    r.updated_at
FROM title_reviews AS r
JOIN profiles AS p ON p.id = r.profile_id
WHERE r.title_id = sqlc.arg(title_id)::uuid
  AND r.profile_id = sqlc.arg(profile_id)::uuid;

-- name: UpdateTitleReview :execrows
UPDATE title_reviews AS r
SET rating = sqlc.arg(rating)::smallint,
    body = sqlc.arg(body)::text,
    updated_at = NOW()
FROM profiles AS p, titles AS t
WHERE r.title_id = sqlc.arg(title_id)::uuid
  AND r.profile_id = sqlc.arg(profile_id)::uuid
  AND p.id = r.profile_id
  AND p.user_id = sqlc.arg(user_id)::uuid
  AND t.id = r.title_id
  AND t.archived_at IS NULL;

-- name: DeleteTitleReview :execrows
DELETE FROM title_reviews AS r
USING profiles AS p
WHERE r.title_id = sqlc.arg(title_id)::uuid
  AND r.profile_id = sqlc.arg(profile_id)::uuid
  AND p.id = r.profile_id
  AND p.user_id = sqlc.arg(user_id)::uuid;