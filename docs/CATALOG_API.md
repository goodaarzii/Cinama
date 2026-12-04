# Catalog API

Catalog endpoints are public and read-only. They let clients browse titles, genres, people, cast, seasons, and episodes. Catalog authoring is intentionally deferred until admin authorization exists.

Apply the schema with `task migrate:up`. A new database has no catalog entries; to try the endpoints locally, execute `seeds/catalog_demo.sql` against the same database used by the API. The fixture is safe to run more than once and creates a sample movie, series, genres, cast, season, and episodes.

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