# Architecture

## Recommended approach

Start with a **modular monolith**. Keep one deployable API and one PostgreSQL database initially, but organize code by business capability. Do not split the project into microservices just to demonstrate architecture.

Use Clean Architecture boundaries inside each important module:

```text
HTTP request
    -> transport/http (Gin handler, DTO, validation)
    -> application (use case / orchestration)
    -> domain (entities, value objects, business rules)
    <- application ports (interfaces the use case needs)
    <- infrastructure (PostgreSQL, Redis, object storage implementations)
```

The dependency direction is inward. Domain and application packages must not import Gin, SQL drivers, Redis clients, or FFmpeg wrappers.

## Suggested project layout as the codebase grows

```text
cmd/
  api/main.go                 # composition root: config + dependency wiring + server lifecycle
  worker/main.go              # later: background jobs entry point
internal/
  platform/
    config/                   # environment/config loading
    postgres/                 # database connection and transaction setup
    redis/                    # Redis client setup
    storage/                  # MinIO/S3 client setup
  transport/http/             # root router and global HTTP middleware
  modules/
    identity/
      domain/                 # User and credential rules
      application/            # Register, Login, token lifecycle use cases + ports
      infrastructure/postgres/ # SQLC-backed repository implementations
      transport/http/         # Gin handlers, request/response DTOs, routes
    profiles/
      domain/                 # Viewing profile rules
      application/            # Profile management and selection use cases
      infrastructure/postgres/ # SQLC-backed profile repository
      transport/http/         # Authenticated profile routes and DTOs
    catalog/
      domain/
      application/
      infrastructure/postgres/
      transport/http/
    subscription/
      domain/
      application/
      infrastructure/postgres/
      transport/http/
    playback/
      domain/
      application/
      infrastructure/postgres/
      transport/http/
  shared/                      # only genuinely cross-module types/utilities
migrations/
queries/
docs/
```

Do not create every directory on day one. Add a module's layers when the first use case needs them.

## Patterns to use

- **Modular monolith / feature modules:** each business capability owns its code.
- **Clean Architecture / dependency inversion:** outer delivery and persistence details depend on inner business contracts.
- **Use-case pattern:** one application operation per meaningful user action, e.g. `RegisterUser`, `GetTitle`, `StartPlayback`.
- **Repository port:** define the interface near the application use case that consumes it; implement it in infrastructure.
- **Constructor injection:** wire concrete implementations in `cmd/api/main.go`; avoid a service locator or global DB variable.
- **DTO mapping:** HTTP request/response structs stay in the transport layer; do not expose database models directly.

Avoid generic base repositories, one giant `Service` type, global mutable state, and interfaces created without a real second implementation or testing need.

## Request flow example

```text
POST /api/v1/auth/register
  -> identity transport handler
  -> RegisterUser.Execute(ctx, input)
  -> password policy + domain rules
  -> UserRepository.Create(ctx, user)
  -> PostgreSQL implementation using SQLC
  -> response DTO
```

The handler should handle HTTP concerns only. The use case should own the operation's business flow. The repository should persist and retrieve data, not make business decisions.

## Router conventions

- Global middleware is registered once in `internal/transport/http/router.go`.
- Each module exposes `RegisterRoutes(group, handler)` from its own `transport/http/routes.go`.
- Keep URL versioning at `/api/v1`.
- Keep health endpoints outside the business API, e.g. `/health/live` and later `/health/ready`.
- Add readiness checks only when dependencies such as PostgreSQL and Redis exist; liveness should not fail merely because a downstream dependency is temporarily unavailable.

## First implementation sequence

1. Run this HTTP skeleton and verify `/health/live`.
2. Add PostgreSQL connection setup, migrations, and SQLC configuration.
3. Implement the first vertical slice: register user (handler -> use case -> repository -> database).
4. Add login and authenticated profile management, including ownership checks and selection.
5. Add catalog read endpoints.
6. Add subscriptions and playback only after the core account/profile/catalog flow works.
7. Add Redis, Asynq, MinIO, FFmpeg, and the worker process when their use cases arrive.
8. Add Docker Compose and CI before Kubernetes. Kubernetes is a deployment step, not the starting architecture.
