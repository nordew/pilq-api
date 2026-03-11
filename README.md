# pilq api

Backend for Pilq — a waitlist management service with email confirmation.

Built with Go, Fiber, PostgreSQL, and Resend for transactional emails.

## Stack

- **Go 1.25** — HTTP server on [Fiber](https://gofiber.io/)
- **PostgreSQL 18** — main data store
- **Resend** — email delivery (confirmation flow)
- **Prometheus + Grafana + Loki** — monitoring & logs

## Getting started

Copy `.env.dev` to `.env` and tweak if needed, then:

```bash
docker compose up -d
```

This brings up the API on `:3000`, Postgres, runs migrations, and starts the monitoring stack (Prometheus, Grafana on `:3001`, Loki + Promtail).

## Project structure

```
cmd/api/          — entrypoint
internal/
  config/         — env-based config (PILQ_ prefix)
  entity/         — domain types
  handler/        — HTTP handlers, DTOs, validation
  service/        — business logic, interfaces
  storage/        — PostgreSQL repositories
  server/         — Fiber setup, middleware, routes
pkg/
  apperr/         — app-level error types → HTTP status mapping
  logger/         — zap wrapper with context & request tracing
  clients/        — postgres pool, resend client
migrations/       — SQL migrations (golang-migrate)
infra/            — Prometheus, Grafana, Loki configs
```

Hexagonal architecture — handlers depend on services, services define interfaces that storage implements. Each feature is a vertical slice.

## Useful commands

```bash
# run tests
go test ./...

# tests with race detector
go test -race ./...

# format
gofmt -w . && goimports -w .

# lint
go vet ./...

# build
CGO_ENABLED=0 go build -ldflags="-s -w" -o ./bin/api ./cmd/api

# run migrations manually
docker compose up migrate
```

## Config

All configuration is done through environment variables with `PILQ_` prefix. Check `internal/config/config.go` for the full list and defaults.

## Observability

Grafana is available at `http://localhost:3001` (admin/admin). Pre-configured datasources for Prometheus and Loki. Request tracing via `X-Ray-Id` header.
