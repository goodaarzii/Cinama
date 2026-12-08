# Catalog API

Catalog browsing endpoints are public. Admin Catalog read and write endpoints require a valid JWT for an account whose database role is `admin`; the role is checked on every admin request. Admin reads include archived records when requested and expose stream URLs needed by the editor; public responses never include stream URLs.

Apply the schema and user-role migrations with `task migrate:up`. A new database has no catalog entries; you can either use the admin endpoints below or execute `seeds/catalog_demo.sql` against the same database used by the API. The fixture is safe to run more than once and creates a sample movie, series, genres, cast, season, and episodes.

The API base URL is `http://localhost:8080/api/v1`.

## Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/catalog/featured` | List titles selected for the home-page slider |
| `GET` | `/catalog/titles` | Search and browse titles |
| `GET` | `/catalog/titles/{titleId}` | Title metadata, genres, and cast |
| `GET` | `/catalog/titles/{titleId}/reviews` | Public rating summary and paginated reviews |
| `GET` | `/catalog/titles/{titleId}/seasons` | Seasons for a series |
| `GET` | `/catalog/seasons/{seasonId}/episodes` | Episodes for a season |
| `GET` | `/catalog/genres` | List genres and their slugs |
| `GET` | `/catalog/people` | Search and page people |
| `GET` | `/catalog/people/{personId}` | Person biography, portrait, and movie/series credits |
| `GET` | `/catalog/{ownerType}/{ownerId}/images` | List a Catalog item's images |
| `GET` | `/admin/catalog/titles` | Search and page titles for the admin editor; optionally include archived records (admin) |
| `GET` | `/admin/catalog/titles/{titleId}` | Load complete title, genre/cast links, archive state, and movie video URL for editing (admin) |
| `GET` | `/admin/catalog/titles/{titleId}/seasons` | List seasons, optionally including archived seasons (admin) |
| `GET` | `/admin/catalog/seasons/{seasonId}/episodes` | List episodes and their video URLs, optionally including archived episodes (admin) |
| `POST` | `/admin/catalog/genres` | Create a genre (admin) |
| `POST` | `/admin/catalog/people` | Create a person (admin) |
| `POST` | `/admin/catalog/titles` | Create a movie or series, optionally with genre and cast links (admin) |
| `POST` | `/admin/catalog/titles/{titleId}/seasons` | Create a season for a series (admin) |
| `POST` | `/admin/catalog/seasons/{seasonId}/episodes` | Create an episode in a series season (admin) |
| `PATCH` | `/admin/catalog/genres/{genreId}` | Update a genre (admin) |
| `DELETE` | `/admin/catalog/genres/{genreId}` | Delete an unreferenced genre (admin) |
| `PATCH` | `/admin/catalog/people/{personId}` | Update a person (admin) |
| `DELETE` | `/admin/catalog/people/{personId}` | Delete an unreferenced person (admin) |
| `PATCH` | `/admin/catalog/titles/{titleId}` | Update title metadata and/or genre/cast links (admin) |
| `DELETE` | `/admin/catalog/titles/{titleId}` | Archive a title (admin) |
| `PATCH` | `/admin/catalog/seasons/{seasonId}` | Update season metadata (admin) |
| `DELETE` | `/admin/catalog/seasons/{seasonId}` | Archive a season (admin) |
| `PATCH` | `/admin/catalog/episodes/{episodeId}` | Update episode metadata (admin) |
| `DELETE` | `/admin/catalog/episodes/{episodeId}` | Archive an episode (admin) |
| `POST` | `/admin/catalog/{ownerType}/{ownerId}/images` | Add image metadata (admin) |
| `PATCH` | `/admin/catalog/images/{imageId}` | Update image metadata (admin) |
| `DELETE` | `/admin/catalog/images/{imageId}` | Delete an image record (admin) |

All admin requests use `Authorization: Bearer {{token}}` and `Content-Type: application/json`. Create genres and people first if the title needs them; use their returned IDs in `genre_ids` and `cast[].person_id`. Dates use `YYYY-MM-DD`; image and video links must be absolute `http://` or `https://` URLs. Title creation and its genre/cast links are saved in one transaction.

The React admin workspace is available at `/admin` when using the web client. It supports searchable title editing, genre/cast assignment, primary poster and backdrop URLs, movie stream URLs, series seasons and episode streams, plus separate genre and people maintenance. Mark a movie or series as **Show in home slider** to include it in the public featured list; the home page automatically advances through featured titles every five seconds. Its Admin navigation entry is shown for admin accounts; the API still independently enforces the admin role. Archived titles are included in the editor only when its archived filter is enabled. Admin title list query parameters are `q`, `type`, `include_archived`, `page`, and `page_size`.

Selecting a cast or crew member on a title details page opens their dedicated public profile, which includes the primary portrait, biography, and active movie/series credits. Each credit links back to the corresponding title page.

`GET /catalog/featured` returns selected, non-archived movies and series in recently-updated-first order. The `limit` query parameter defaults to `5` and accepts values from `1` to `20`; the web client requests up to `20` so all selected entries can appear in its slider. When no title is selected yet, the home page falls back to the first catalog result.

Example request bodies:

```json
{"name":"Science Fiction","slug":"science-fiction"}
```

```json
{"name":"Example Actor","biography":"An example performer."}
```

```json
{
  "type":"movie",
  "title":"Example Film",
  "description":"A sample movie.",
  "release_date":"2024-06-01",
  "runtime_minutes":110,
  "maturity_rating":"PG-13",
  "video_url":"https://media.example.com/movie/master.m3u8",
  "is_featured":true,
  "genre_ids":["<genre-id>"],
  "cast":[{"person_id":"<person-id>","role":"actor","character_name":"Alex","billing_order":1}]
}
```

```json
{"season_number":1,"name":"Season 1","release_date":"2024-06-01"}
```

```json
{"episode_number":1,"title":"Pilot","description":"The first episode.","release_date":"2024-06-01","runtime_minutes":45,"video_url":"https://media.example.com/series/episode-1/master.m3u8"}
```

Create requests return `201 Created` with the created resource. Invalid input returns `400`, a non-admin account gets `403`, a missing referenced resource returns `404`, and duplicate genres/seasons/episodes return `409`.

PATCH requests return `200 OK` with the updated resource. Fields omitted from the body stay unchanged. Send `null` to clear nullable values such as image/video URLs, maturity rating, runtime, and season/episode release dates; title `release_date` is required and cannot be cleared. Send an empty `genre_ids` or `cast` array to remove all links; these arrays cannot be `null`. Use `{"archived":false}` to restore a previously archived title, season, or episode. Invalid patches return `400`, missing resources return `404`, and uniqueness or reference conflicts return `409`.

## Video links

Movies can have a `video_url` on the title. Series are containers, so assign a separate `video_url` to each playable episode instead; a series title itself cannot have one. Public Catalog responses do not include stream URLs. An authenticated playback request checks profile ownership and the account's active subscription, then returns the URL only when it creates a playback session. This stores a URL only—it does not upload, host, validate HLS playback, check licensing, or protect a public media link from being copied once returned. Use media you are authorized to link to.

For example, set a movie stream while creating it, or add/change/clear it later with `PATCH /admin/catalog/titles/{titleId}` using `{"video_url":"https://media.example.com/movie/master.m3u8"}` or `{"video_url":null}`. Set an episode stream through its create request above or `PATCH /admin/catalog/episodes/{episodeId}` with the same `video_url` field. Do not fetch a stream from Catalog details; use `POST /playback/sessions` as described in [Playback API](PLAYBACK_API.md).

DELETE requests return `200 OK` with `{"success":true,"message":"..."}`. Titles, seasons, and episodes are archived instead of physically removed; their messages say “archived successfully.” Archived resources are hidden from public browsing; archiving a title also makes its seasons and episodes unavailable publicly without deleting them. Genre and person deletion is permanent and returns `409 Conflict` while any title still references that record, including archived titles.

## Images

The image table is the canonical source for all Catalog images; it does not upload, copy, resize, or serve image files. Clients should render the returned `url` directly. The image owner is constrained by a foreign key to exactly one title, person, season, or episode. Migration `00010` copies existing title poster/backdrop and person profile URLs into primary image records, then removes the duplicate URL columns. Public title and person responses retain `poster_url`, `backdrop_url`, and `profile_image_url` as convenience fields resolved from the primary image of that type. All other image records and licensing metadata are available from the images endpoint.

`ownerType` is one of `titles`, `people`, `seasons`, or `episodes`. Image types allowed for titles are `poster`, `backdrop`, `still`, `logo`, and `other`; people allow `profile` and `other`; seasons allow `poster`, `backdrop`, `still`, and `other`; episodes allow `poster`, `still`, and `other`. Public listing returns an empty `images` array when an item has no gallery images and returns `404` for missing or archived owners. Images are ordered by type, primary status, `sort_order`, and creation time. Each owner may have at most one primary image per type; a conflicting primary change returns `409`.

Image URLs and non-empty `source_url` values must be absolute HTTP or HTTPS URLs. `alt_text`, `attribution`, `source_url`, and `license` are retained as metadata. Record attribution and the license for external images whenever required; clients should display attribution as required by that license.

Create an image for a title (admin token required):

```json
{
  "image_type":"poster",
  "url":"https://images.example/poster.jpg",
  "alt_text":"Example Film poster",
  "attribution":"Example creator",
  "source_url":"https://images.example/source-page",
  "license":"CC BY 4.0",
  "sort_order":0,
  "is_primary":true
}
```

For example, the repeatable fixture includes a Big Buck Bunny poster sourced from Wikimedia Commons. Its listing request is:

```bash
curl --location '{{baseUrl}}/catalog/titles/66666666-6666-4666-8666-666666666666/images'
```

The image metadata includes the Wikimedia source page, `CC BY 3.0`, and the attribution `(c) copyright Blender Foundation | www.bigbuckbunny.org`. The [Commons file page](https://commons.wikimedia.org/wiki/File:Big_buck_bunny_poster_big.jpg) and [Blender project license](https://peach.blender.org/about) contain the source/license details.

In Postman, set `baseUrl` to `http://localhost:8080/api/v1` and `token` to an admin access token. Import these requests separately using **Import → Raw text**:

```bash
curl --location '{{baseUrl}}/catalog/titles/66666666-6666-4666-8666-666666666666/images'
```

```bash
curl --location --request POST '{{baseUrl}}/admin/catalog/titles/66666666-6666-4666-8666-666666666666/images' --header 'Authorization: Bearer {{token}}' --header 'Content-Type: application/json' --data '{"image_type":"still","url":"https://images.example/still.jpg","alt_text":"A scene from Big Buck Bunny","attribution":"Example creator","source_url":"https://images.example/source-page","license":"CC BY 4.0","sort_order":1,"is_primary":false}'
```

```bash
curl --location --request PATCH '{{baseUrl}}/admin/catalog/images/{{imageId}}' --header 'Authorization: Bearer {{token}}' --header 'Content-Type: application/json' --data '{"alt_text":"Updated descriptive text","sort_order":2}'
```

```bash
curl --location --request DELETE '{{baseUrl}}/admin/catalog/images/{{imageId}}' --header 'Authorization: Bearer {{token}}'
```

Image creation returns `201`, updates return `200`, and deletion returns `200 OK` with a success/message confirmation. Updates only change included fields; use an empty string to clear a text metadata field and `null` to clear `source_url`. File uploads and object storage are intentionally not included yet.

Example update bodies (title, person, season/episode, and restore respectively):

```json
{"title":"Updated Film","genre_ids":[],"cast":[]}
```

```json
{"name":"Updated Performer"}
```

```json
{"release_date":null}
```

```json
{"archived":false}
```

The titles endpoint accepts these optional query parameters:

| Parameter | Values |
| --- | --- |
| `q` | Case-insensitive title/description search; up to 100 characters |
| `type` | `movie` or `series` |
| `genre` | Genre slug, for example `science-fiction` |
| `year` | Release year from 1888 through 2200 |
| `sort` | `title`, `release_date`, or `created_at`; defaults to `release_date` |
| `order` | `asc` or `desc`; defaults to `desc` |
| `page` | One-based page number; defaults to `1` |
| `page_size` | 1–100 results; defaults to `20` |

Title and people lists return a `pagination` object with `page`, `page_size`, `total_count`, and `total_pages`. Invalid filters or pagination return `400`; unknown IDs return `404`; requesting seasons for a movie returns `400`.

Use the featured slider endpoint to verify the titles selected in the admin panel:

```bash
curl --location '{{baseUrl}}/catalog/featured'
```

Set `limit` to return a different number, for example `{{baseUrl}}/catalog/featured?limit=10`. Title creation accepts `is_featured`; title updates accept `is_featured` as a boolean, for example `PATCH /admin/catalog/titles/{titleId}` with `{"is_featured":true}`. Featured results never include video URLs.

## Sample data IDs

After running the optional fixture, use these IDs for detail requests:

- Sample movie: `11111111-1111-4111-8111-111111111111`
- Sample series: `22222222-2222-4222-8222-222222222222`
- Sample season: `33333333-3333-4333-8333-333333333333`
- Sample cast member: `cccccccc-cccc-4ccc-8ccc-cccccccccccc`
- Big Buck Bunny poster demo title: `66666666-6666-4666-8666-666666666666`