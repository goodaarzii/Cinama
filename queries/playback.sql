-- name: StartPlaybackSession :one
WITH playable_media AS (
    SELECT t.id AS media_id, t.id AS title_id, NULL::uuid AS episode_id, t.video_url
    FROM titles AS t
    WHERE sqlc.arg(content_type)::text = 'movie'
      AND t.id = sqlc.arg(content_id)::uuid
      AND t.type = 'movie'
      AND t.archived_at IS NULL

    UNION ALL

    SELECT e.id AS media_id, NULL::uuid AS title_id, e.id AS episode_id, e.video_url
    FROM episodes AS e
    JOIN seasons AS s ON s.id = e.season_id
    JOIN titles AS t ON t.id = s.title_id
    WHERE sqlc.arg(content_type)::text = 'episode'
      AND e.id = sqlc.arg(content_id)::uuid
      AND e.archived_at IS NULL
      AND s.archived_at IS NULL
      AND t.archived_at IS NULL
      AND t.type = 'series'
), created_session AS (
    INSERT INTO playback_sessions (user_id, profile_id, title_id, episode_id)
    SELECT
        sqlc.arg(user_id)::uuid,
        sqlc.arg(profile_id)::uuid,
        playable_media.title_id,
        playable_media.episode_id
    FROM playable_media
    WHERE playable_media.video_url IS NOT NULL
      AND btrim(playable_media.video_url) <> ''
    RETURNING id, title_id, episode_id, started_at
)
SELECT created_session.id::text AS id, playable_media.video_url AS stream_url, created_session.started_at
FROM created_session
JOIN playable_media ON
    (created_session.title_id IS NOT NULL AND playable_media.title_id = created_session.title_id)
    OR (created_session.episode_id IS NOT NULL AND playable_media.episode_id = created_session.episode_id);

-- name: StopPlaybackSession :one
UPDATE playback_sessions
SET ended_at = COALESCE(ended_at, NOW())
WHERE id = sqlc.arg(id)::uuid
  AND user_id = sqlc.arg(user_id)::uuid
RETURNING id::text AS id;