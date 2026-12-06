-- +goose Up

CREATE TABLE playback_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    title_id UUID REFERENCES titles(id) ON DELETE CASCADE,
    episode_id UUID REFERENCES episodes(id) ON DELETE CASCADE,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at TIMESTAMPTZ,
    CONSTRAINT playback_sessions_one_content CHECK (num_nonnulls(title_id, episode_id) = 1),
    CONSTRAINT playback_sessions_end_after_start CHECK (ended_at IS NULL OR ended_at >= started_at)
);

CREATE INDEX playback_sessions_user_recent_idx ON playback_sessions (user_id, started_at DESC);
CREATE INDEX playback_sessions_active_user_idx ON playback_sessions (user_id, id) WHERE ended_at IS NULL;

-- +goose Down

DROP TABLE playback_sessions;