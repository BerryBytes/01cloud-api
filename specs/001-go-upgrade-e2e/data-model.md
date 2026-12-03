# Data Model: Go Version Bump, Dependency Upgrade & E2E

This feature adds **no** persistent schema. Principle III forbids schema changes in maintenance
work. The entities below are configuration and test-harness artifacts.

## DependencyDeferralEntry (`research.md` § R6)

| Field | Type | Rule |
|---|---|---|
| module | Go module path | unique |
| current_version | semver | the version in go.mod after this feature |
| available_target | module path + version | the newer, rewrite-requiring target |
| reason | text | required and non-empty |
| follow_up | spec id | required, e.g. `spec 002` |

Validation: every direct module reported by `go list -m -u` as having an update MUST appear here
(SC-006).

## E2EEnvironment (`e2e/docker-compose.yml` + `e2e/.env.e2e`)

Fields: `E2EEnvironment.services` (table below: image, health condition, port env), `E2EEnvironment.appConfig` (env block below), `E2EEnvironment.lifecycle`.

| Service | Image (pinned) | Health condition | Host port env (default) |
|---|---|---|---|
| postgres | `postgres:17-alpine` | `pg_isready` | `E2E_PG_PORT` (15432) |
| redis | `redis:8-alpine` | `redis-cli ping` | `E2E_REDIS_PORT` (16379) |
| rabbitmq | `rabbitmq:4-management-alpine` | `rabbitmq-diagnostics -q ping` | `E2E_AMQP_PORT` (15672) |

`E2EEnvironment.appConfig` – env passed to the binary:
`DB_DRIVER=postgres DB_HOST=127.0.0.1 DB_PORT=$E2E_PG_PORT DB_USER/DB_PASSWORD/DB_NAME=e2e`
`REDIS_SERVER_URL=127.0.0.1:$E2E_REDIS_PORT CACHE_TYPE=redis` (T026 confirms the accepted value in `api/utils/cache`)
`MESSAGE_TYPE=rabbitmq RABBITMQ_URL=amqp://e2e:e2e@127.0.0.1:$E2E_AMQP_PORT/`
`API_SECRET=<random per run> USER_AUTO_APPROVE=true BASE_URL=http://127.0.0.1:8081`
Unset: GCP/AWS/SaaS credentials, `GRPC_*_SERVER`.

`E2EEnvironment.lifecycle`: `down -v` → `up --wait` → app boot → `/healthz` 200 → tests → logs dumped → `down -v`
(always, via `trap`).

## E2ETestUser

| Field | Rule |
|---|---|
| email | `e2e+<unix-nano>@example.test`, unique per run |
| password | random per run |
| role | non-admin |
| lifetime | one test run. The volume is destroyed on teardown |

## Seeded Admin (existing, `api/seed/seeder.go`)

`admin@admin.com`, admin. Used read-only by the admin-path scenarios. Its credentials come from
the seeder and are valid only inside the throwaway e2e database.

## Known limitation

The API listen address `:8081` is hard-coded (`api/server.go`). `e2e/run.sh` MUST fail fast with a clear message if 8081 is busy. Making it configurable is out of scope (it would change the binary's behavior).
