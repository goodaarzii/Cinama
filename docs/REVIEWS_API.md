# Title Reviews API

Reviews are public and belong to a profile, not to an account. Each profile may leave one review per active movie or series, with a 1–5 star rating and optional written text (up to 2,000 characters). The title page uses the public list and rating summary; a signed-in viewer can create, edit, or delete the review belonging to their selected profile.

Apply the pending migration with `task migrate:up`, then restart the API with `task app:run`. In Postman, set `baseUrl` to `http://localhost:8080/api/v1`, `token` to the access token without the `Bearer ` prefix, `profileId` to a profile owned by that account, and `titleId` to an active movie or series ID.

Import each cURL using **Import → Raw text**. These commands use Postman variable syntax and are intended to be imported one at a time.

## List public reviews

No token is needed. The average and review count cover all reviews; the page contains at most 10 by default. Choose `sort=newest` (default), `sort=highest`, or `sort=lowest`; rating sorts break ties by newest first.

```bash
curl --location '{{baseUrl}}/catalog/titles/{{titleId}}/reviews?page=1&page_size=10&sort=newest'
```

## Read your profile's review

This returns `404` until the selected profile has reviewed that title.

```bash
curl --location '{{baseUrl}}/profiles/{{profileId}}/reviews/{{titleId}}' \
--header 'Authorization: Bearer {{token}}'
```

## Create a review

Rating must be an integer from 1 to 5; `body` can be empty or omitted.

```bash
curl --location --request POST '{{baseUrl}}/profiles/{{profileId}}/reviews/{{titleId}}' \
--header 'Authorization: Bearer {{token}}' \
--header 'Content-Type: application/json' \
--data '{"rating":5,"body":"A lovely film with a memorable ending."}'
```

Posting a second review for the same profile/title returns `409 Conflict`; edit the existing review instead. The profile must belong to the JWT account.

## Update your review

```bash
curl --location --request PATCH '{{baseUrl}}/profiles/{{profileId}}/reviews/{{titleId}}' \
--header 'Authorization: Bearer {{token}}' \
--header 'Content-Type: application/json' \
--data '{"rating":4,"body":"Updated thoughts after a rewatch."}'
```

## Delete your review

```bash
curl --location --request DELETE '{{baseUrl}}/profiles/{{profileId}}/reviews/{{titleId}}' \
--header 'Authorization: Bearer {{token}}'
```

Delete returns `200 OK` with `{"success":true,"message":"Review deleted successfully."}`. Requests for an unowned profile are rejected; user IDs are always taken from the JWT, never from request data.