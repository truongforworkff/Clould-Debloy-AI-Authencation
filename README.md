# auth-service

Authentication service in Go (Gin + GORM + PostgreSQL). Provides registration,
login with rotating refresh tokens, session management and a profile endpoint.
The data model also covers OAuth identities, organizations and roles, which are
migrated but not yet exposed over HTTP.

## Requirements

- Docker and Docker Compose v2 — this is the supported way to run the service
- Go 1.25 only if you want to build outside a container

## Quick start

```bash
make setup   # creates .env from .env.example with a freshly generated JWT_SECRET
make up      # builds the image and starts postgres + app
make logs    # follow application logs
```

The API is then on `http://localhost:8081`.

Without `make`:

```bash
cp .env.example .env
# set JWT_SECRET, e.g. openssl rand -base64 48
docker compose up -d --build
```

`docker compose up` refuses to start when `JWT_SECRET` is unset. That is
deliberate — shipping a default signing key would make every deployment
forgeable.

### Hot reload during development

```bash
make dev
```

This swaps in `Dockerfile.dev`, mounts the source into the container and runs
`air`, so saving a `.go` file rebuilds and restarts the server.

## Endpoints

| Method | Path                    | Auth   | Description                                  |
| ------ | ----------------------- | ------ | -------------------------------------------- |
| GET    | `/healthz`              | –      | Liveness; never touches the database         |
| GET    | `/readyz`               | –      | Readiness; pings the database                |
| POST   | `/auth/register`        | –      | Create an account                            |
| POST   | `/auth/login`           | –      | Exchange credentials for a token pair        |
| POST   | `/auth/refresh`         | –      | Rotate a refresh token into a new pair       |
| GET    | `/auth/me`              | Bearer | Profile, read from the database              |
| PATCH  | `/auth/me`              | Bearer | Update `full_name` and `avatar_url`          |
| POST   | `/auth/change-password` | Bearer | Change the password; revokes every session   |
| POST   | `/auth/logout`          | Bearer | End one session                              |
| POST   | `/auth/logout-all`      | Bearer | End every session of the account             |

`/auth/refresh` is deliberately unauthenticated: callers reach it precisely
because their access token has expired. Refresh tokens are opaque random
strings, not JWTs, so they can be revoked; only their SHA-256 hash is stored.
Rotation is enforced, and replaying a spent token revokes every session the
account has.

### Example

```bash
curl -X POST http://localhost:8081/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"dev@example.com","username":"devuser","password":"supersecret123"}'

TOKEN=$(curl -s -X POST http://localhost:8081/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"dev@example.com","password":"supersecret123"}' \
  | sed -n 's/.*"access_token":"\([^"]*\)".*/\1/p')

curl http://localhost:8081/auth/me -H "Authorization: Bearer $TOKEN"
```

## Testing

```bash
go test ./... -count=1         # no database needed; add -race on Unix
./scripts/test_api.sh          # smoke test against a running server
```

On Windows there is no `make`; use `go test` directly, `.\scripts\setup.ps1`
instead of `make setup`, `docker compose up -d --build` instead of `make up`,
and `.\scripts\test_api.ps1` instead of the shell script (same 61 checks).

`test/api` drives the real router, handlers, service, DTO validation and JWT
middleware with an in-memory repository standing in for PostgreSQL, so the HTTP
contract is covered without any infrastructure. `scripts/test_api.sh` then
checks the same flow end to end against a live server, which is what catches
migration and configuration problems. `api/auth.http` holds the same requests
for VS Code REST Client / GoLand.

`docs/TESTING.md` (Vietnamese) is the self-contained testing guide: starting
the service with Docker, all three layers, the per-endpoint case list,
troubleshooting, and what the tests deliberately do not cover.
`docs/TEST-CASES.md` holds 62 numbered manual test cases with a results table,
for a tester who does not read Go. `docs/HUONG-DAN.md` covers running the
service on Windows.

## Requirements specification

`docs/REQUIREMENTS.md` is the Markdown rendering of the platform specification
(`AUTOSR4.DOC`, v6.0): 132 functional requirements across blocks A–F, each with
its description, acceptance criteria and priority. Committed so requirements
are greppable and reviewable in the repo rather than living only in a Word file
someone has to be sent.

This service implements part of section 2.1, Authentication and User
Management, in block A. The appendix at the end of that document records which
of those requirements are done, which are partial, and what still blocks the
rest.

## Database design

`docs/DATABASE-DESIGN.md` is the platform data model derived from those 132
requirements: 64 tables across 11 schemas, with Mermaid ER diagrams GitHub
renders inline and a note on each table saying which requirement put it there.
`docs/database.dbml` is the same schema in DBML — paste it into
[dbdiagram.io](https://dbdiagram.io/d) for an interactive diagram, or run
`npx @dbml/cli dbml2sql --postgres docs/database.dbml` to get the DDL.

That design is the target, not the current state. What `internal/model`
migrates today is a small subset and is **not** compatible with it; adopting
the design is a migration, not a rename. Three schema decisions are
deliberately left open at the end of the document because answering them
guesses at business rules the specification never states.

## Configuration

All settings come from the environment; see `.env.example` for the full list.
`config.Load` applies defaults and refuses to start on an invalid combination,
so misconfiguration surfaces at boot rather than on the first request.

| Variable                        | Default       | Notes                                            |
| ------------------------------- | ------------- | ------------------------------------------------ |
| `APP_PORT`                      | `8081`        | HTTP listen port                                 |
| `APP_ENV`                       | `development` | `production` enables Gin release mode            |
| `DB_HOST`                       | `localhost`   | Compose overrides this to `postgres`             |
| `DB_SSLMODE`                    | `disable`     | Rejected when `APP_ENV=production`               |
| `JWT_SECRET`                    | –             | Required, minimum 32 characters                  |
| `JWT_ACCESS_EXPIRE`             | `15m`         | Go duration string                               |
| `JWT_REFRESH_EXPIRE`            | `168h`        | Refresh token lifetime                           |
| `GITHUB_*` / `GITLAB_*`         | empty         | OAuth credentials, unused until the flow lands   |

`.env` is gitignored. Never commit real credentials.

## Layout

```
cmd/server         entry point, wiring and graceful shutdown
internal/config    environment loading and validation
internal/database  connection pool, retry, migrations
internal/handler   HTTP handlers
internal/middleware JWT authentication
internal/model     GORM models (schema "auth")
internal/repository data access
internal/routes    router construction
internal/service   business logic
pkg/jwt            access token signing and verification
pkg/token          opaque refresh tokens and their hashes
```

## Notes on running

- Schema migrations run automatically at startup via GORM `AutoMigrate`.
- The app waits for the postgres healthcheck before starting, and retries the
  connection for up to ~20s, so a slow or restarting database does not turn
  into a crash loop.
- `SIGTERM` triggers a graceful shutdown with a 15s drain window, so
  `docker compose down` does not cut off in-flight requests.
