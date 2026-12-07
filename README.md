# Cinama — Go VOD Backend Project

## 1. Project Overview

I'm starting a Video on Demand (VOD) backend project called **Cinama**.

The goal is to build a realistic, portfolio-quality backend that demonstrates mid-level Go backend engineering skills.

This is my second major Go project. My previous project was Dakeh, an e-commerce application built using Go, Gin, PostgreSQL, Docker, Goose, SQLC, and Postman.

I want Cinama to be more ambitious and demonstrate:
- Clean backend architecture
- Database design and optimization
- Authentication and authorization
- REST API design
- Background processing
- Caching
- Media storage and processing
- Docker and Kubernetes
- Testing and observability

This is a learning project, but I want its architecture and implementation to resemble a professionally developed backend.

## 2. My Background and Working Style

I'm an Android developer with 8+ years of experience.

My main technologies:
- Kotlin
- Java
- Android architecture
- MVVM / MVI
- Clean Architecture
- Dependency Injection
- Coroutines
- REST APIs
- WebSockets

I'm learning Go and backend engineering.

I have already worked with:
- Go
- Gin
- PostgreSQL
- Docker
- Goose migrations
- SQLC
- Postman
- Repository/use-case/handler architecture

### How I want ChatGPT to work with me

This is very important:

1. Don't write the entire project for me.
2. Explain architectural decisions before implementation.
3. Let me write the code myself.
4. Give focused code examples when needed.
5. Explain why a particular design is good or bad.
6. Review my architecture and folder structure.
7. Don't unnecessarily rewrite code that already works.
8. Prefer incremental development.
9. Don't introduce complicated patterns without a reason.
10. Treat this as a collaborative software engineering project.

I prefer understanding the design rather than blindly copying code.

## 3. Architecture

The selected architecture is:

**Modular Monolith + Clean Architecture**

This is one Go application with independent business modules.

It is NOT a microservices project initially.

Each module should have clear responsibilities and boundaries.

Proposed modules:
- Identity
- Profiles
- Catalog
- Subscription
- Playback
- Notification
- Admin

### Internal architecture

Each module can contain:

- domain
- application
- infrastructure
- transport

Responsibilities:

**Domain**
- Entities
- Value objects
- Business rules
- Domain errors

**Application**
- Use cases
- Repository interfaces
- Business operation orchestration

**Infrastructure**
- PostgreSQL implementations
- Redis integrations
- Object storage
- External integrations

**Transport**
- Gin handlers
- Request DTOs
- Response DTOs
- Route registration

### Design patterns

Use:
- Modular Monolith
- Clean Architecture
- Use Case Pattern
- Repository Pattern
- Dependency Injection
- DTO Pattern

Use manual dependency injection initially.

Avoid unnecessary abstractions.

## 4. Technology Stack

### Backend
- Go
- Gin

### Database
- PostgreSQL
- pgx
- SQLC
- Goose

### Caching and background processing
- Redis
- Asynq

### Media
- MinIO for local S3-compatible storage
- FFmpeg
- ffprobe
- HLS

### Authentication
- JWT access tokens
- Opaque refresh tokens with rotation

### Documentation
- OpenAPI 3.1
- Swagger UI
- README
- Mermaid ER diagrams

### Frontend
- React
- TypeScript
- Vite

### Infrastructure
- Docker
- Docker Compose
- GitHub Actions
- Kubernetes
- Helm

### Monitoring
- Prometheus
- Grafana
- OpenTelemetry
- k6

Don't introduce all technologies immediately. Add them when the roadmap reaches the relevant stage.

## 5. Proposed Project Structure

```text
cinama/
│
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── worker/
│       └── main.go
│
├── internal/
│   ├── platform/
│   │   ├── config/
│   │   ├── postgres/
│   │   ├── redis/
│   │   └── storage/
│   │
│   ├── transport/
│   │   └── http/
│   │       ├── router.go
│   │       └── middleware/
│   │
│   └── modules/
│       ├── identity/
│       │   ├── domain/
│       │   ├── application/
│       │   ├── infrastructure/
│       │   └── transport/
│       │
│       ├── profiles/
│       │   ├── domain/
│       │   ├── application/
│       │   ├── infrastructure/
│       │   └── transport/
│       │
│       ├── catalog/
│       ├── subscription/
│       ├── playback/
│       ├── notification/
│       └── admin/
│
├── migrations/
├── queries/
├── docs/
├── deployments/
├── scripts/
├── go.mod
└── README.md
```

This is a target structure. Do not create every folder immediately.

## 6. Product Requirements

Cinama is a VOD platform where users can:

- Register and log in.
- Create multiple viewing profiles.
- Keep favorites and watchlists separate for each profile.
- Browse movies and series.
- Search and filter content.
- View movie details.
- Browse seasons and episodes.
- Subscribe to a plan.
- Maintain a watchlist.
- Start and stop playback sessions.
- Access media according to subscription entitlement.

Administrators can:

- Create and update movies.
- Create series, seasons, and episodes.
- Manage genres and metadata.
- Upload media files.
- Trigger media processing.
- Monitor processing jobs.

Billing will initially be simulated. No real payment gateway is required.

## 7. Development Roadmap

### Phase 1 — Foundation
- Initialize Go module.
- Create main.go.
- Create configuration package.
- Create HTTP router.
- Add health endpoints.
- Add structured logging.
- Implement graceful shutdown.

### Phase 2 — Database
- PostgreSQL connection.
- Docker Compose.
- Goose migrations.
- SQLC configuration.
- Initial schema.
- Database health checks.

### Phase 3 — Identity
- User entity.
- User repository interface.
- PostgreSQL repository.
- Registration use case.
- Login use case.
- Password hashing.
- JWT access token.
- Refresh token rotation.
- Logout and token revocation.
- Authentication middleware.

### Phase 4 — Profiles
- List and view profiles.
- Create profile.
- Update profile.
- Delete profile.
- Select profile.
- Profile ownership and authorization.

Profile selection is client-held: clients keep the selected profile ID and future profile-scoped APIs validate that it belongs to the authenticated account.

### Phase 5 — Catalog
- Movies.
- Series.
- Seasons.
- Episodes.
- Genres.
- People and cast.
- Search.
- Pagination.
- Filtering.
- Sorting.
- Image galleries with source, attribution, and license metadata.

Catalog provides public browse endpoints and admin-only create, update, and delete endpoints for titles and their related genres, people, seasons, episodes, and image metadata. Admins can mark movies and series as featured for the public home-page slider; the client rotates selected titles every five seconds. Images are referenced by URL; uploads and object storage are deferred. Titles, seasons, and episodes are archived rather than physically deleted; genres and people can only be deleted when no catalog records reference them. See [Catalog API](docs/CATALOG_API.md) for routes, filters, request bodies, and optional local sample data.

### Phase 6 — Subscription
- Public subscription-plan listing and account-level subscriptions.
- Free demo activation, cancellation, status, and expiration.
- Playback entitlement checks for future playback authorization.

Subscriptions currently use a seeded 30-day free plan and do not connect to a payment provider. See [Subscription API](docs/SUBSCRIPTION_API.md) for routes and Postman examples.

### Phase 7 — Favorites and Watchlist
- Keep lists scoped to a profile.
- Add and remove favorites.
- Add and remove titles from the watchlist.
- List watchlist.

Favorites and Watchlist are profile-scoped, protected by JWT authentication, and only include active catalog titles. See [Favorites and Watchlist API](docs/LIBRARY_API.md) for routes and Postman examples.

### Phase 8 — Playback
- Create playback session.
- Check subscription entitlement.
- Validate content availability.
- Return playback information.
- Stop session.

Playback sessions are authenticated, verify profile ownership and active subscription entitlement, and return the movie/episode stream URL. Raw stream URLs are omitted from public Catalog responses; static public media links remain shareable after they are returned. See [Playback API](docs/PLAYBACK_API.md) for request examples and limitations. Standalone Watch Progress is intentionally deferred.

### Phase 9 — Reviews
- Show public review lists and average ratings on title details.
- Allow one review per profile and title, with a 1–5 rating and optional text.
- Let profile owners create, edit, and delete their own review.

See [Title Reviews API](docs/REVIEWS_API.md) for endpoint details and Postman examples. Reviews are profile-scoped, and account identity is always derived from the JWT.

### Phase 10 — Media Processing
- MinIO integration.
- Upload media.
- FFmpeg integration.
- HLS packaging.
- Store media metadata.
- Track processing status.

### Phase 11 — Background Jobs
- Redis.
- Asynq.
- Media processing jobs.
- Retry policies.
- Scheduled jobs.

### Phase 12 — Production Readiness
- Unit tests.
- Integration tests.
- API tests.
- Structured logging.
- Error handling.
- OpenAPI documentation and Postman collection.
- GitHub Actions.

### Phase 13 — Deployment
- Docker images.
- Docker Compose.
- Kubernetes.
- Helm.
- Health probes.
- Resource limits.
- Deployment configuration.

### Phase 14 — Observability
- Prometheus.
- Grafana.
- OpenTelemetry.
- Metrics.
- Tracing.
- k6 load testing.

## 8. API Development Strategy

Don't design every API and implement them all later.

For each feature, follow this workflow:

1. Define functional requirements.
2. Define business rules.
3. Design database tables.
4. Define API endpoints.
5. Define request and response DTOs.
6. Define status codes and error responses.
7. Create Goose migration.
8. Write SQLC queries.
9. Implement domain.
10. Implement application use case.
11. Implement repository.
12. Implement HTTP handler.
13. Register routes.
14. Test with Postman.
15. Document the API.

Complete one feature before starting another.

### CI and PostgreSQL integration tests

GitHub Actions runs Go formatting, tests, and vet; verifies SQLC output and queries; validates Goose migrations; and runs the migration chain up, down, and up again against PostgreSQL 16. The integration test exercises database-backed admin authorization and catalog creation, profile ownership, review lifecycle and uniqueness, subscription entitlement, and playback session start/stop.

To run the PostgreSQL integration test locally, start the database and apply migrations first. The test uses uniquely named fixtures and removes them when it finishes; a dedicated test database is still recommended.

```powershell
$env:CINAMA_TEST_DATABASE_URL = 'postgres://cinama:cinama_dev_password@localhost:5433/cinama?sslmode=disable'
task test:integration
Remove-Item Env:CINAMA_TEST_DATABASE_URL
```

Without `CINAMA_TEST_DATABASE_URL`, the integration test is skipped when running `go test ./...`.

### Catalog workbook import

The workbook importer and its dry-run/apply instructions are documented in [`docs/CATALOG_IMPORT.md`](docs/CATALOG_IMPORT.md). It reads the Excel workbook directly, validates relationships, and imports the current Catalog data in a single transaction.

## 9. Current API Routes

The OpenAPI 3.1 contract is in [`docs/openapi.yaml`](docs/openapi.yaml), and the running API serves an interactive Swagger UI at `http://localhost:8080/docs`; the raw contract is available at `http://localhost:8080/openapi.yaml`. Swagger UI lets you browse endpoints and try requests in a browser, separately from Postman. Its UI assets load from a CDN, so the browser needs internet access. For protected requests, click **Authorize** and enter your access token; the OpenAPI definition adds the `Bearer` scheme. The importable Postman collection is in [`docs/Cinama.postman_collection.json`](docs/Cinama.postman_collection.json). Import it into Postman and select your environment with `baseUrl = http://localhost:8080/api/v1`; the Login request saves the returned token to `{{token}}`.

| Area | Routes | Access |
| --- | --- | --- |
| Health | `GET /health/live`, `GET /health/ready` | Public |
| API info | `GET /api/v1/` | Public |
| Identity | `POST /auth/register`, `POST /auth/login`, `GET /auth/me`, `PATCH /auth/me`, `PATCH /auth/me/passwords` | Register/login public; remaining routes require JWT |
| Admin identity | `GET /admin/me` | JWT + admin role |
| Profiles | `GET /profiles`, `POST /profiles`, `GET /profiles/{profileId}`, `POST /profiles/{profileId}/select`, `PATCH /profiles/{profileId}`, `DELETE /profiles/{profileId}` | JWT |
| Public Catalog | `GET /catalog/featured`, `GET /catalog/titles`, `GET /catalog/titles/{titleId}`, `GET /catalog/titles/{titleId}/seasons`, `GET /catalog/seasons/{seasonId}/episodes`, `GET /catalog/genres`, `GET /catalog/people`, `GET /catalog/people/{personId}`, `GET /catalog/{ownerType}/{ownerId}/images` | Public |
| Reviews | `GET /catalog/titles/{titleId}/reviews`, `GET/POST/PATCH/DELETE /profiles/{profileId}/reviews/{titleId}` | Listing public; profile operations require JWT and profile ownership |
| Catalog administration | Read/create/update/archive titles, seasons, and episodes; manage genres, people, and images under `/admin/catalog/...` | JWT + admin role |
| Favorites and Watchlist | `GET/POST /profiles/{profileId}/favorites`, `DELETE /profiles/{profileId}/favorites/{titleId}`, `GET/POST /profiles/{profileId}/watchlist`, `DELETE /profiles/{profileId}/watchlist/{titleId}` | JWT |
| Subscriptions | `GET /subscriptions/plans`, `GET /subscriptions/me`, `POST /subscriptions/subscribe`, `POST /subscriptions/cancel` | Plans public; remaining routes require JWT |
| Playback | `POST /playback/sessions`, `DELETE /playback/sessions/{sessionId}` | JWT |

Successful create operations return `201` with the created resource; reads and updates return `200` with their resource or list representation. Successful delete, password-change, collection-removal, and playback-stop operations return `200` with `{"success":true,"message":"..."}`. Errors use `{"error":"..."}` with an appropriate HTTP status. Standalone Watch Progress, refresh/logout, media uploads, and streaming processing are not implemented.

## 10. Initial Starting Point

I want to begin with Phase 1 only.

Our first tasks:

1. Create the Cinama repository.
2. Initialize the Go module.
3. Set up cmd/api/main.go.
4. Set up internal/platform/config.
5. Set up internal/transport/http/router.go.
6. Configure Gin.
7. Add GET /health/live.
8. Add GET /health/ready.
9. Configure environment variables.
10. Add structured logging.
11. Add graceful shutdown.
12. Run and test the application.

After Phase 1, move to PostgreSQL, Goose, and SQLC.

## 11. Important Architectural Decisions

- One application initially, not microservices.
- One PostgreSQL database initially.
- Modules should not directly access another module's internal repository.
- Application logic should not depend on Gin.
- Domain logic should not depend on PostgreSQL.
- Keep dependency injection explicit.
- Avoid premature abstraction.
- Keep API DTOs separate from domain entities.
- Use context.Context for operations that may block or need cancellation.
- Use transactions for operations that must succeed or fail together.
- Use migrations for every database schema change.

## 12. How to Start This Conversation

Please act as my backend software architect and Go mentor.

Start by helping me implement Phase 1.

Don't generate the entire project.

First explain the proposed folder structure, main.go, configuration, router, and dependency wiring. Then guide me through implementing them incrementally.

I want to understand every important architectural decision and write the code myself.

The project name is **Cinama**. Keep this name consistent in examples, documentation, and package references.

## 13. Web demo

The responsive React client is in [`web`](web). Start PostgreSQL and apply migrations if needed, then run the API in one GoLand Terminal:

```text
task db:up
task migrate:up
task app:run
```

In a second terminal, start the web client:

```text
cd web
npm install
npm run dev
```

Open `http://127.0.0.1:5173`. Admin users can open the Catalog Studio from the Admin tab or directly at `/admin`; it supports title, artwork, genre, cast, season, episode, and stream-link management. Vite proxies `/api` requests to the Go API at `http://localhost:8080`, so the API does not need a separate CORS configuration. Run `npm run build` in `web` to validate and create the production bundle in `web/dist`.

For the supplied branding, copy `logoOne.svg` to `web/public/logo-one.svg` and `logoTwo.svg` to `web/public/logo-two.svg`; see [`web/BRANDING.md`](web/BRANDING.md). Until the large logo is present, the header displays a Cinama wordmark. The demo UI is intentionally separate from the Go server; serve the production bundle with a static web host or reverse proxy.