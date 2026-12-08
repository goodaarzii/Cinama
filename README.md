# Cinama

Cinama is a video-on-demand demo built as a Go modular monolith with a PostgreSQL-backed API and a responsive React web client. It supports account and profile management, public catalog discovery, admin catalog authoring, profile-scoped favourites and watchlists, reviews, free demo subscriptions, and HLS playback sessions.

> This is a learning/demo application. Playback access is checked by the API, but the sample HLS links are external and may be public or shareable. The project does not upload, host, or transcode video.

## Features

- JWT account authentication, database-backed `user`/`admin` roles, and profile ownership checks.
- Public movie/series discovery with search, genre filtering, pagination, featured titles, and a recently-added shelf.
- Admin Catalog Studio for title, season, episode, genre, people, artwork metadata, and video-link management.
- Profile-specific favourites and watchlists; profile-scoped reviews with public rating summaries.
- A free, simulated subscription used by the playback entitlement flow.
- Authenticated movie/episode playback sessions and a browser HLS player.
- OpenAPI 3.1, Swagger UI, a Postman collection, Go tests, PostgreSQL integration tests, and GitHub Actions CI.

## Architecture

The API is a modular monolith. Business modules live under `internal/modules` and follow domain, application, infrastructure, and HTTP transport boundaries. `internal/platform` contains shared technical components such as configuration and PostgreSQL/SQLC; `internal/transport/http` assembles the API and module routes. Dependencies are wired explicitly in `cmd/api`.

```text
cmd/
  api/                    API server entry point
  catalog-import/         Excel catalog importer
internal/
  modules/                identity, profiles, catalog, library, subscription,
                          playback, reviews, and health modules
  platform/               configuration, PostgreSQL, generated SQLC code
  transport/http/          router and cross-module wiring
migrations/                ordered Goose schema migrations
queries/                   SQLC query source
seeds/                     repeatable local demo catalog fixture
docs/                      API guides, OpenAPI, Postman collection
web/                       React + TypeScript + Vite client and admin studio
```

## Database model

The diagram is derived from the current Goose migrations. GitHub renders Mermaid diagrams directly in this README.

```mermaid
erDiagram
    USERS {
        uuid id PK
        text email UK
        text password_hash
        text role
    }
    PROFILES {
        uuid id PK
        uuid user_id FK
        varchar name
    }
    TITLES {
        uuid id PK
        varchar type
        varchar title
        date release_date
        boolean is_featured
        timestamptz archived_at
        text video_url "movie only"
    }
    GENRES {
        uuid id PK
        varchar name
        varchar slug UK
    }
    TITLE_GENRES {
        uuid title_id PK
        uuid genre_id PK
    }
    PEOPLE {
        uuid id PK
        varchar name
        text biography
    }
    TITLE_CAST {
        uuid title_id PK
        uuid person_id PK
        varchar role PK
        varchar character_name
        integer billing_order
    }
    SEASONS {
        uuid id PK
        uuid title_id FK
        integer season_number
        timestamptz archived_at
    }
    EPISODES {
        uuid id PK
        uuid season_id FK
        integer episode_number
        text video_url
        timestamptz archived_at
    }
    CATALOG_IMAGES {
        uuid id PK
        uuid title_id FK "nullable owner"
        uuid person_id FK "nullable owner"
        uuid season_id FK "nullable owner"
        uuid episode_id FK "nullable owner"
        varchar image_type
        text url
        boolean is_primary
    }
    SUBSCRIPTION_PLANS {
        uuid id PK
        varchar code UK
        integer duration_days
        boolean can_play
    }
    USER_SUBSCRIPTIONS {
        uuid id PK
        uuid user_id FK
        uuid plan_id FK
        varchar status
        timestamptz starts_at
        timestamptz ends_at
    }
    PROFILE_FAVORITES {
        uuid profile_id PK
        uuid title_id PK
        timestamptz created_at
    }
    PROFILE_WATCHLIST {
        uuid profile_id PK
        uuid title_id PK
        timestamptz created_at
    }
    TITLE_REVIEWS {
        uuid id PK
        uuid title_id FK
        uuid profile_id FK
        smallint rating
        text body
    }
    PLAYBACK_SESSIONS {
        uuid id PK
        uuid user_id FK
        uuid profile_id FK
        uuid title_id FK "movie content, nullable"
        uuid episode_id FK "episode content, nullable"
        timestamptz started_at
        timestamptz ended_at
    }

    USERS ||--o{ PROFILES : owns
    USERS ||--o{ USER_SUBSCRIPTIONS : has
    SUBSCRIPTION_PLANS ||--o{ USER_SUBSCRIPTIONS : grants
    TITLES ||--o{ TITLE_GENRES : classified_as
    GENRES ||--o{ TITLE_GENRES : categorizes
    TITLES ||--o{ TITLE_CAST : credits
    PEOPLE ||--o{ TITLE_CAST : appears_in
    TITLES ||--o{ SEASONS : contains
    SEASONS ||--o{ EPISODES : contains
    TITLES ||--o{ CATALOG_IMAGES : artwork
    PEOPLE ||--o{ CATALOG_IMAGES : portrait
    SEASONS ||--o{ CATALOG_IMAGES : artwork
    EPISODES ||--o{ CATALOG_IMAGES : stills
    PROFILES ||--o{ PROFILE_FAVORITES : saves
    TITLES ||--o{ PROFILE_FAVORITES : favourited
    PROFILES ||--o{ PROFILE_WATCHLIST : saves
    TITLES ||--o{ PROFILE_WATCHLIST : watchlisted
    PROFILES ||--o{ TITLE_REVIEWS : writes
    TITLES ||--o{ TITLE_REVIEWS : receives
    USERS ||--o{ PLAYBACK_SESSIONS : starts
    PROFILES ||--o{ PLAYBACK_SESSIONS : watches
    TITLES ||--o{ PLAYBACK_SESSIONS : movie_sessions
    EPISODES ||--o{ PLAYBACK_SESSIONS : episode_sessions
```

`title_genres`, `title_cast`, and both profile collection tables use composite primary keys. `catalog_images` keeps explicit nullable foreign keys for each supported owner type; a database constraint requires exactly one owner. A playback session similarly references exactly one movie title or episode. Series streams are assigned to episodes, not to the series container. A profile can review a given title once.

## Run locally

### Requirements

- Go version from `go.mod`, Docker Desktop with Docker Compose, and [Task](https://taskfile.dev/).
- `goose` and `sqlc` on `PATH` for migrations and SQL validation.
- Node.js 22+ and npm for the web client and browser tests.

### Configure and start the API

From the repository root, copy `.env.example` to `.env`. Keep the example database values if using the included Compose service; replace `JWT_SECRET` with a private random secret of at least 32 characters. `.env` is ignored by Git.

Run these commands in separate GoLand Terminal sessions as indicated; keep the API command running:

```text
task db:up
task migrate:up
task app:run
```

The API listens on `http://localhost:8080`. Verify it with `GET http://localhost:8080/health/ready`.

### Start the web client

In another terminal:

```text
cd web
npm ci
npm run dev
```

Open `http://127.0.0.1:5173`. Vite proxies `/api` requests to the Go API. Admin users can open the Admin tab to use Catalog Studio. Optional Cinama SVG logos can be placed in `web/public` as described in [`web/BRANDING.md`](web/BRANDING.md); a text mark is used when the logo is absent.

## API documentation and catalog data

- Interactive Swagger UI: `http://localhost:8080/docs` (its UI assets require browser internet access).
- OpenAPI contract: [`docs/openapi.yaml`](docs/openapi.yaml), also served at `http://localhost:8080/openapi.yaml`.
- Postman collection: [`docs/Cinama.postman_collection.json`](docs/Cinama.postman_collection.json). Set `baseUrl` to `http://localhost:8080/api/v1`; login stores the access token as `{{token}}`.
- API-specific behavior and request examples: [`docs`](docs), including [Catalog](docs/CATALOG_API.md), [Reviews](docs/REVIEWS_API.md), and [Playback](docs/PLAYBACK_API.md).
- Excel catalog import, dry-run, and apply instructions: [`docs/CATALOG_IMPORT.md`](docs/CATALOG_IMPORT.md).

Public Catalog reads do not return raw stream URLs. Playback requests require a valid JWT, an owned profile, and an active playback entitlement; the API then returns the external movie or episode URL. This is an application-level check, not DRM or stream-host protection: a static public HLS URL can still be copied after it is returned.

## Tests and CI

Run backend validation from the repository root:

```text
go test ./...
go vet ./...
sqlc vet
goose -dir migrations validate
```

The PostgreSQL integration test is opt-in. Point it at a disposable test database, then run `task test:integration`:

```powershell
$env:CINAMA_TEST_DATABASE_URL = 'postgres://cinama:cinama_dev_password@localhost:5433/cinama?sslmode=disable'
task test:integration
Remove-Item Env:CINAMA_TEST_DATABASE_URL
```

Run the frontend production build and browser tests from `web`:

```text
npm run build
npx playwright install chromium
npm run test:e2e
```

The browser tests mock API responses, so they do not need a running API or database. GitHub Actions runs Go formatting/tests/vet, SQLC checks, migration validation and up/down/up, plus the Chromium browser journey.

## Roadmap

### Delivered

- Go API foundation, PostgreSQL migrations, SQLC queries, health checks, and CI.
- Identity, database-backed admin roles, multiple profiles, Catalog browsing and management, image metadata, featured slider, and Excel import.
- Profile-scoped favourites/watchlists and reviews; free demo subscriptions and authenticated playback sessions.
- Responsive React experience, full-page title details and cast/crew filmographies, genre shelves, recently-added discovery, Reviews, and admin Catalog Studio with free-plan management.
- OpenAPI/Swagger UI and Postman collection.

### Current focus

- Improve playback feedback and controls, and keep the guest-to-playback journey covered by browser tests.
- Polish discovery and responsive states as the demo catalog grows.

### Intentionally deferred

- Standalone Continue Watching/watch progress.
- Uploading and hosting media, signed streaming URLs, MinIO, FFmpeg/HLS processing, and background workers.
- Real billing, Redis, and production deployment/observability infrastructure.

These additions should be driven by a concrete demo requirement rather than introduced before the external-link project needs them.