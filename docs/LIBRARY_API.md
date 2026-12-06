# Favorites and Watchlist API

Favorites and Watchlist are independent lists for each viewing profile. Every route requires a bearer token. The authenticated account ID comes from the JWT; clients provide a `profileId` path segment, which the API verifies belongs to that account. A title can be in both lists, but cannot be duplicated within one list. Repeating an add is safe. Archived titles cannot be added and are omitted from list responses.

## Routes

| Method | Path | Behavior |
| --- | --- | --- |
| `GET` | `/api/v1/profiles/:profileId/favorites` | Lists active titles saved as favorites. |
| `POST` | `/api/v1/profiles/:profileId/favorites` | Adds a title to favorites. |
| `DELETE` | `/api/v1/profiles/:profileId/favorites/:titleId` | Removes a title from favorites; repeating the request is safe. |
| `GET` | `/api/v1/profiles/:profileId/watchlist` | Lists active watchlist titles. |
| `POST` | `/api/v1/profiles/:profileId/watchlist` | Adds a title to the watchlist. |
| `DELETE` | `/api/v1/profiles/:profileId/watchlist/:titleId` | Removes a title from the watchlist; repeating the request is safe. |

The add request body is `{"title_id":"<catalog-title-id>"}`. New entries return `201 Created` with `{"title_id":"...","added":true}`; duplicate entries return `200 OK` with `added: false`. Successful list requests return `200 OK` with a `titles` array containing each title's ID, title, type, optional poster URL, and save time. Remove requests return `200 OK` with `{"success":true,"message":"..."}`; repeating a removal is safe.

An invalid request returns `400`; a profile not owned by the authenticated account or an unknown/archived title returns `404`. The lists are separate, so adding a title to one never implicitly adds or removes it from the other.

## Postman examples

Set these environment variables:

- `baseUrl` = `http://localhost:8080/api/v1`
- `token` = your access token, without the `Bearer ` prefix
- `profileId` = a profile ID owned by the account
- `titleId` = an active catalog title ID

Import each request separately using **Import → Raw text**. Use `Authorization: Bearer {{token}}` on every request.

List favorites:

```bash
curl --location '{{baseUrl}}/profiles/{{profileId}}/favorites' \
--header 'Authorization: Bearer {{token}}'
```

Add a favorite:

```bash
curl --location '{{baseUrl}}/profiles/{{profileId}}/favorites' \
--header 'Authorization: Bearer {{token}}' \
--header 'Content-Type: application/json' \
--data '{"title_id":"{{titleId}}"}'
```

Remove a favorite:

```bash
curl --location --request DELETE '{{baseUrl}}/profiles/{{profileId}}/favorites/{{titleId}}' \
--header 'Authorization: Bearer {{token}}'
```

List the watchlist:

```bash
curl --location '{{baseUrl}}/profiles/{{profileId}}/watchlist' \
--header 'Authorization: Bearer {{token}}'
```

Add a title to the watchlist:

```bash
curl --location '{{baseUrl}}/profiles/{{profileId}}/watchlist' \
--header 'Authorization: Bearer {{token}}' \
--header 'Content-Type: application/json' \
--data '{"title_id":"{{titleId}}"}'
```

Remove a title from the watchlist:

```bash
curl --location --request DELETE '{{baseUrl}}/profiles/{{profileId}}/watchlist/{{titleId}}' \
--header 'Authorization: Bearer {{token}}'
```

Apply the pending schema with `task migrate:up`, then start the API with `task app:run` before testing.