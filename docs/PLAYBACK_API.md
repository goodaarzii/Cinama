# Playback API

Playback endpoints require a valid JWT. Starting a session verifies that the selected profile belongs to the authenticated account, checks the account's active subscription, and confirms the requested movie or episode is active and has a video URL.

| Method | Path | Purpose |
| --- | --- | --- |
| `POST` | `/playback/sessions` | Authorize and start playback (JWT required) |
| `DELETE` | `/playback/sessions/{sessionId}` | End a session owned by the authenticated account (JWT required) |

Set Postman `baseUrl` to `http://localhost:8080/api/v1` and `token` to the access token. The free demo subscription must be active. A profile ID is required, but the account ID is always taken from the JWT.

Start a movie session (use a movie ID that has `video_url` assigned by an admin):

```bash
curl --location '{{baseUrl}}/playback/sessions' \
--header 'Authorization: Bearer {{token}}' \
--header 'Content-Type: application/json' \
--data '{"profile_id":"{{profileId}}","content_type":"movie","content_id":"{{movieId}}"}'
```

For a series episode, set `content_type` to `episode` and `content_id` to the episode ID. The response is `201 Created` and includes `id`, `profile_id`, `content_type`, `content_id`, `stream_url`, and `started_at`. Save the returned `id` as `playbackSessionId` to end the session:

```bash
curl --location --request DELETE '{{baseUrl}}/playback/sessions/{{playbackSessionId}}' \
--header 'Authorization: Bearer {{token}}'
```

Stopping a session returns `200 OK` with `{"success":true,"message":"Playback session stopped successfully."}` and is safe to repeat by its owner. Missing, archived, or unlinked content returns `404`; a profile not owned by the account also returns `404`; an inactive or missing subscription returns `403`; malformed input returns `400`.

The API hides raw video URLs from public Catalog responses, but a public/static HLS URL can still be copied and shared after the authorized playback response. Enforcing stream-level access requires a media host/CDN that supports signed, expiring URLs or equivalent access control; this demo does not provide that protection.