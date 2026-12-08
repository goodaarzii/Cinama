# Subscription API

The subscription module currently provides a simulated, account-level free subscription. It has no payment provider or billing integration. Applying migration `00007_create_subscription_tables.sql` inserts the `free` plan, which grants playback entitlement for 30 days.

## Routes

| Method | Path | Auth | Behavior |
| --- | --- | --- | --- |
| `GET` | `/api/v1/subscriptions/plans` | Public | Lists active plans. |
| `POST` | `/api/v1/admin/subscriptions/plans` | Admin | Creates an active free plan. Use code `free` for the web app's Activate Free Pass action. |
| `GET` | `/api/v1/subscriptions/me` | Bearer token | Returns the account's latest subscription and `has_playback_access`; before subscribing, `subscription` is `null`. |
| `POST` | `/api/v1/subscriptions/subscribe` | Bearer token | Activates the requested free plan for 30 days. |
| `POST` | `/api/v1/subscriptions/cancel` | Bearer token | Cancels the active subscription immediately and removes playback access. |

The authenticated account is always taken from the JWT; clients must not send a user ID. Repeated activation while the account already has an active subscription returns `409 Conflict`. Once a subscription expires or is cancelled, a new free subscription can be activated. Subscription history is retained.

If the `subscription_plans` table is empty, the normal subscribe endpoint returns `404` because it cannot find the requested plan. Sign in with an admin account, open the Admin area, select **subscriptions**, and create a free plan with code `free`; use a positive duration such as 30 days and enable playback if the demo should play sample videos. Alternatively, import this request in Postman (**Import → Raw text**) using an admin token:

```bash
curl --location '{{baseUrl}}/admin/subscriptions/plans' \
--header 'Authorization: Bearer {{token}}' \
--header 'Content-Type: application/json' \
--data '{"code":"free","name":"Free Demo","description":"Free access to the demo catalog for 30 days.","duration_days":30,"can_play":true}'
```

Plan codes must be unique; a duplicate returns `409 Conflict`. New plans are always free and active. This endpoint does not accept a price or create a paid/billing plan.

## Postman examples

Set the environment variables:

- `baseUrl` = `http://localhost:8080/api/v1`
- `token` = the account's access token, without the `Bearer ` prefix

Import each request separately using **Import → Raw text**. Add the authorization header to the protected requests: `Authorization: Bearer {{token}}`.

List available plans (no token required):

```bash
curl --location '{{baseUrl}}/subscriptions/plans'
```

Subscribe to the free plan:

```bash
curl --location '{{baseUrl}}/subscriptions/subscribe' \
--header 'Authorization: Bearer {{token}}' \
--header 'Content-Type: application/json' \
--data '{"plan_code":"free"}'
```

Check your subscription and playback access:

```bash
curl --location '{{baseUrl}}/subscriptions/me' \
--header 'Authorization: Bearer {{token}}'
```

Cancel the active subscription immediately:

```bash
curl --location --request POST '{{baseUrl}}/subscriptions/cancel' \
--header 'Authorization: Bearer {{token}}'
```

Expected statuses: plan list and current subscription return `200`; subscribe returns `201`; cancel returns `200`. An account without a subscription gets `200` with `subscription: null` and `has_playback_access: false`; cancel when there is no active subscription returns `404`.

Apply the schema and seed plan before running the API with `task migrate:up`, then start it with `task app:run`.