-- name: ListSubscriptionPlans :many
SELECT
    id::text AS id,
    code,
    name,
    description,
    duration_days,
    is_free,
    can_play,
    created_at,
    updated_at
FROM subscription_plans
WHERE is_active
ORDER BY duration_days, name;

-- name: CreateSubscriptionPlan :one
INSERT INTO subscription_plans (
    code,
    name,
    description,
    duration_days,
    is_free,
    can_play,
    is_active
)
VALUES (
    sqlc.arg(code),
    sqlc.arg(name),
    sqlc.arg(description),
    sqlc.arg(duration_days),
    TRUE,
    sqlc.arg(can_play),
    TRUE
)
RETURNING
    id::text AS id,
    code,
    name,
    description,
    duration_days,
    is_free,
    can_play,
    created_at,
    updated_at;

-- name: ExpireUserSubscriptions :exec
UPDATE user_subscriptions
SET status = 'expired',
    updated_at = NOW()
WHERE user_id = sqlc.arg(user_id)::uuid
  AND status = 'active'
  AND ends_at <= NOW();

-- name: CreateUserSubscription :one
WITH selected_plan AS (
    SELECT id, code, name, description, duration_days, is_free, can_play
    FROM subscription_plans
    WHERE code = sqlc.arg(plan_code)
      AND is_active
      AND is_free
), created_subscription AS (
    INSERT INTO user_subscriptions (user_id, plan_id, status, starts_at, ends_at)
    SELECT
        sqlc.arg(user_id)::uuid,
        selected_plan.id,
        'active',
        NOW(),
        NOW() + make_interval(days => selected_plan.duration_days)
    FROM selected_plan
    RETURNING *
)
SELECT
    created_subscription.id::text AS id,
    created_subscription.user_id::text AS user_id,
    selected_plan.id::text AS plan_id,
    selected_plan.code AS plan_code,
    selected_plan.name AS plan_name,
    selected_plan.description AS plan_description,
    selected_plan.duration_days AS plan_duration_days,
    selected_plan.is_free AS plan_is_free,
    selected_plan.can_play AS plan_can_play,
    created_subscription.status,
    created_subscription.starts_at,
    created_subscription.ends_at,
    created_subscription.cancelled_at,
    created_subscription.created_at,
    created_subscription.updated_at
FROM created_subscription
JOIN selected_plan ON selected_plan.id = created_subscription.plan_id;

-- name: GetLatestUserSubscription :one
SELECT
    user_subscriptions.id::text AS id,
    user_subscriptions.user_id::text AS user_id,
    subscription_plans.id::text AS plan_id,
    subscription_plans.code AS plan_code,
    subscription_plans.name AS plan_name,
    subscription_plans.description AS plan_description,
    subscription_plans.duration_days AS plan_duration_days,
    subscription_plans.is_free AS plan_is_free,
    subscription_plans.can_play AS plan_can_play,
    CASE
        WHEN user_subscriptions.status = 'active' AND user_subscriptions.ends_at <= NOW() THEN 'expired'
        ELSE user_subscriptions.status
    END::text AS status,
    user_subscriptions.starts_at,
    user_subscriptions.ends_at,
    user_subscriptions.cancelled_at,
    user_subscriptions.created_at,
    user_subscriptions.updated_at
FROM user_subscriptions
JOIN subscription_plans ON subscription_plans.id = user_subscriptions.plan_id
WHERE user_subscriptions.user_id = sqlc.arg(user_id)::uuid
ORDER BY user_subscriptions.created_at DESC, user_subscriptions.id DESC
LIMIT 1;

-- name: CancelLatestUserSubscription :one
WITH cancelled_subscription AS (
    UPDATE user_subscriptions
    SET status = 'cancelled',
        cancelled_at = NOW(),
        updated_at = NOW()
    WHERE id = (
        SELECT id
        FROM user_subscriptions
        WHERE user_id = sqlc.arg(user_id)::uuid
          AND status = 'active'
          AND ends_at > NOW()
        ORDER BY created_at DESC, id DESC
        LIMIT 1
    )
    RETURNING *
)
SELECT
    cancelled_subscription.id::text AS id,
    cancelled_subscription.user_id::text AS user_id,
    subscription_plans.id::text AS plan_id,
    subscription_plans.code AS plan_code,
    subscription_plans.name AS plan_name,
    subscription_plans.description AS plan_description,
    subscription_plans.duration_days AS plan_duration_days,
    subscription_plans.is_free AS plan_is_free,
    subscription_plans.can_play AS plan_can_play,
    cancelled_subscription.status,
    cancelled_subscription.starts_at,
    cancelled_subscription.ends_at,
    cancelled_subscription.cancelled_at,
    cancelled_subscription.created_at,
    cancelled_subscription.updated_at
FROM cancelled_subscription
JOIN subscription_plans ON subscription_plans.id = cancelled_subscription.plan_id;

-- name: HasPlaybackEntitlement :one
SELECT EXISTS (
    SELECT 1
    FROM user_subscriptions
    JOIN subscription_plans ON subscription_plans.id = user_subscriptions.plan_id
    WHERE user_subscriptions.user_id = sqlc.arg(user_id)::uuid
      AND user_subscriptions.status = 'active'
      AND user_subscriptions.ends_at > NOW()
      AND subscription_plans.can_play
);