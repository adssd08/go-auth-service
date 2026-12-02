# Auth service

A Go authentication service built incrementally as a backend engineering lab.

## Prerequisites

- Go 1.26.3 or newer
- Docker with Docker Compose
- golang-migrate CLI (tested with v4.19.1) for database migrations

## Configuration

The application reads environment variables:

| Variable     | Required | Default | Purpose                              |
| ------------ | -------- | ------- | ------------------------------------ |
| HTTP_PORT    | No       | 8080    | HTTP listening port, from 1 to 65535 |
| DATABASE_URL | Yes      | None    | PostgreSQL connection URL            |

Copy the local configuration template:

```sh
cp .env.example .env
```

The Go application does not automatically load `.env`.

## Start locally

From this directory, run:

```sh
sh scripts/dev.sh
```

The script creates `.env` from `.env.example` if missing, exports its
settings, starts PostgreSQL, waits for database health, and starts the API.

Existing `.env` files are preserved. The script sources `.env` as shell
code, so use only trusted local configuration.

The API validates configuration and checks database connectivity with a
five-second deadline before starting HTTP.

## Verify

From another terminal:

```sh
curl -i http://localhost:8080/health
```

Expected: HTTP 200 and `{"status":"ok"}`.

`/health` reports application liveness. It does not check current
database readiness.

## Checks

Run the service unit tests without PostgreSQL:

```sh
go test ./internal/user -count=1 -v
```

These tests use a fake repository to verify email normalization, blank-input
rejection, context forwarding, and error preservation.

For repository integration tests, start PostgreSQL and apply migrations first.
The migration script requires a local `.env` file; copy `.env.example` if you
have not already created one.

```sh
docker compose up -d --wait
sh scripts/migrate.sh up
TEST_DATABASE_URL='postgres://auth:auth_local_password@localhost:5432/auth?sslmode=disable' \
go test ./internal/user/postgres -count=1 -v
```

Use the URL for your local test database if its settings differ. The integration
test creates synthetic users and cleans them up afterward. It verifies creation,
case-insensitive lookup, duplicate-email rejection, and missing-user errors.
It skips when `TEST_DATABASE_URL` is unset or empty.

Run all packages with:

```sh
go test ./...
```

This runs unit tests and checks compilation across the project. Database tests
run only when `TEST_DATABASE_URL` is configured; otherwise they skip. Use
`-count=1` when you need to rerun tests without cached results.

## Stop

Stop the API with Ctrl+C, then stop PostgreSQL:

```sh
docker compose down
```

The named database volume remains available for the next startup.
Graceful API shutdown is not implemented yet.

## Current structure

- cmd/api: application entry point and dependency assembly
- internal/config: environment loading and validation
- internal/database: PostgreSQL pool creation and connectivity check
- internal/http: HTTP handlers
- internal/user: user model, repository contract, and service
- internal/user/postgres: PostgreSQL repository and integration test
- migrations: versioned database schema changes
- scripts: local startup and migration commands
- compose.yml: local PostgreSQL environment
