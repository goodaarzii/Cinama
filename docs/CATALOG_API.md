# Catalog API

Catalog browsing endpoints are public. Catalog creation endpoints require a valid JWT for an account whose database role is `admin`; the role is checked on every write request.

Apply the schema and user-role migrations with `task migrate:up`. A new database has no catalog entries; you can either use the admin endpoints below or execute `seeds/catalog_demo.sql` against the same database used by the API. The fixture is safe to run more than once and creates a sample movie, series, genres, cast, season, and episodes.

The API base URL is `http://localhost:8080/api/v1`.

## Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/catalog/titles` | Search and browse titles |
| `GET` | `/catalog/titles/{titleId}` | Title metadata, genres, and cast |
| `GET` | `/catalog/titles/{titleId}/seasons` | Seasons for a series |
| `GET` | `/catalog/seasons/{seasonId}/episodes` | Episodes for a season |
| `GET` | `/catalog/genres` | List genres and their slugs |
| `GET` | `/catalog/people` | Search and page people |
| `GET` | `/catalog/people/{personId}` | Person biography and image URL |
| `POST` | `/admin/catalog/genres` | Create a genre (admin) |
| `POST` | `/admin/catalog/people` | Create a person (admin) |
| `POST` | `/admin/catalog/titles` | Create a movie or series, optionally with genre and cast links (admin) |
| `POST` | `/admin/catalog/titles/{titleId}/seasons` | Create a season for a series (admin) |
| `POST` | `/admin/catalog/seasons/{seasonId}/episodes` | Create an episode in a series season (admin) |

All admin requests use `Authorization: Bearer {{token}}` and `Content-Type: application/json`. Create genres and people first if the title needs them; use their returned IDs in `genre_ids` and `cast[].person_id`. Dates use `YYYY-MM-DD`; image links must be absolute `http://` or `https://` URLs. Title creation and its genre/cast links are saved in one transaction.

Example request bodies:

```json
{"name":"Science Fiction","slug":"science-fiction"}
```

```json
{"name":"Example Actor","biography":"An example performer.","profile_image_url":"https://example.com/actor.jpg"}
```

```json
{
  "type":"movie",
  "title":"Example Film",
  "description":"A sample movie.",
  "release_date":"2024-06-01",
  "runtime_minutes":110,
  "maturity_rating":"PG-13",
  "poster_url":"https://example.com/poster.jpg",
  "backdrop_url":"https://example.com/backdrop.jpg",
  "genre_ids":["<genre-id>"],
  "cast":[{"person_id":"<person-id>","role":"actor","character_name":"Alex","billing_order":1}]
}
```

```json
{"season_number":1,"name":"Season 1","release_date":"2024-06-01"}
```

```json
{"episode_number":1,"title":"Pilot","description":"The first episode.","release_date":"2024-06-01","runtime_minutes":45}
```

Create requests return `201 Created` with the created resource. Invalid input returns `400`, a non-admin account gets `403`, a missing referenced resource returns `404`, and duplicate genres/seasons/episodes return `409`.

The titles endpoint accepts these optional query parameters:

| Parameter | Values |
| --- | --- |
| `q` | Case-insensitive title/description search; up to 100 characters |
| `type` | `movie` or `series` |
| `genre` | Genre slug, for example `science-fiction` |
| `year` | Release year from 1888 through 2200 |
| `sort` | `title` or `release_date`; defaults to `release_date` |
| `order` | `asc` or `desc`; defaults to `desc` |
| `page` | One-based page number; defaults to `1` |
| `page_size` | 1–100 results; defaults to `20` |

Title and people lists return a `pagination` object with `page`, `page_size`, `total_count`, and `total_pages`. Invalid filters or pagination return `400`; unknown IDs return `404`; requesting seasons for a movie returns `400`.

## Sample data IDs

After running the optional fixture, use these IDs for detail requests:

- Sample movie: `11111111-1111-4111-8111-111111111111`
- Sample series: `22222222-2222-4222-8222-222222222222`
- Sample season: `33333333-3333-4333-8333-333333333333`
- Sample cast member: `cccccccc-cccc-4ccc-8ccc-cccccccccccc`