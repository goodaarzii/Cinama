-- +goose Up

CREATE TABLE subscription_plans (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    duration_days INTEGER NOT NULL CHECK (duration_days > 0),
    is_free BOOLEAN NOT NULL DEFAULT TRUE,
    can_play BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE user_subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    plan_id UUID NOT NULL REFERENCES subscription_plans(id),
    status VARCHAR(20) NOT NULL CHECK (status IN ('active', 'cancelled', 'expired')),
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    cancelled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT user_subscriptions_valid_period CHECK (ends_at > starts_at),
    CONSTRAINT user_subscriptions_cancellation_state CHECK (
        (status = 'cancelled' AND cancelled_at IS NOT NULL)
        OR (status <> 'cancelled' AND cancelled_at IS NULL)
    )
);

CREATE INDEX user_subscriptions_user_history_idx
    ON user_subscriptions (user_id, created_at DESC);
CREATE UNIQUE INDEX user_subscriptions_one_active_per_user_idx
    ON user_subscriptions (user_id)
    WHERE status = 'active';

INSERT INTO subscription_plans (code, name, description, duration_days, is_free, can_play)
VALUES ('free', 'Free Demo', 'Free access to the demo catalog for 30 days.', 30, TRUE, TRUE)
ON CONFLICT (code) DO NOTHING;

-- +goose Down

DROP TABLE user_subscriptions;
DROP TABLE subscription_plans;