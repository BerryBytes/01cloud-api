# Phase 0 Research: Go Version Bump, Dependency Upgrade & E2E

**Method**: an empirical trial upgrade in a throwaway git worktree on 2026-12-03. Every
decision below comes from build, vet, test, govulncheck and golangci-lint output, not from
changelogs alone.

## Baseline (before change)

| Check | Result |
|---|---|
| Go | `go 1.22` in go.mod, CI `1.22`, Dockerfile `golangci/golangci-lint:v1.57.0` (Go 1.22) |
| `go build ./...` / `go vet ./...` | pass |
| `go test ./...` | pass (3 packages with tests: controllers, models, registry) |
| govulncheck | **98** vulnerabilities (stdlib go1.23.2, amqp091-go, x/net, klauspost/compress, …) |
| golangci-lint v2.15.0 (no repo config) | **69** pre-existing issues (21 errcheck, 48 staticcheck) |
| Outdated direct deps | 36 |

## R1 – Toolchain

- **Decision**: Go **1.27.4**. go.mod: `go 1.27` + `toolchain go1.27.4`. CI `go-version: '1.27.4'`.
- **Rationale**: latest stable release (go.dev/dl lists 1.27.4 and 1.26.11 as supported). Stdlib
  vulns are fixed only in ≥1.26.9/1.26.11. `GOTOOLCHAIN=auto` lets older local Go download it.
- **Alternatives**: 1.26.11, which is supported but drops out of support at the 1.28 release, so
  it would buy less runway.

## R2 – Upgrade method

- **Decision**: `go get -t -u ./...`, then `go mod tidy`. This also upgrades transitive modules.
- **Rationale**: a direct-only upgrade fails. `github.com/berrybytes/01cloud-store@v1.0.0` (the
  only version that exists) pulls `cloud.google.com/go/firestore@v1.2.0`, which imports the
  removed monolithic `google.golang.org/genproto/googleapis/firestore/v1`. Only upgrading
  transitive modules resolves a consistent graph.
- **Note**: `jinzhu/gorm` (→ v1.9.16) and `aws-sdk-go` (→ v1.55.8) **are** bumped, because both
  stay in their current major.

## R3 – API breaks found in the trial (all mechanical, all verified to compile)

| Module | Change | Fix | Files |
|---|---|---|---|
| `docker/docker` v28 | `pkg/archive` is a deprecated shim, broken against `moby/go-archive` | import `github.com/moby/go-archive` (+`/compression` for `Gzip`), drop `docker/docker` | `api/utils/helper/file_utils.go`, `api/controllers/plugin_controller.go` |
| `docker/docker` | `pkg/fileutils.CopyFile` only reason to keep docker | local `copyFile(src,dst) (int64,error)` helper with identical semantics | `api/utils/storage/storage_helper.go` |
| `prometheus/client_golang` v1.25 | `API.Query`/`QueryRange` return `(Value, Warnings, Infos, error)` | add one `_` per call (37 sites) | `api/utils/prometheus/prometheus_helper.go` |
| `ktrysmt/go-bitbucket` v0.12 | `NewOAuthbearerToken` returns `(*Client, error)` | handle and return the error (do **not** discard it) | `api/utils/git/bitbucket.go` (3 sites) |
| `parnurzeal/gorequest` v0.3 | `AppendHeader` removed | `Set` (identical, since only one `token` header goes on a fresh request) | `api/controllers/cicd_receiver.go` (2 sites) |

The k8s (0.18→0.37) and helm (3.1→3.22) upgrades compiled unchanged: the code only uses their
type packages (`core/v1`, `meta/v1`, `pkg/release`).

## R4 – Deprecated / archived module swaps (FR-003)

| From | To | Rationale |
|---|---|---|
| `github.com/dgrijalva/jwt-go` (archived, CVE-2020-26160) | `github.com/golang-jwt/jwt/v5` | Official fork. Code uses only `MapClaims`, `NewWithClaims`, `Parse`, `SigningMethodHMAC` (1 file: `api/auth/token.go`). v5 still validates `exp` on `MapClaims`. Keep the exact claim names and the HS256 method. |
| `github.com/golang/mock` (archived) | `go.uber.org/mock` | Maintained fork, same API. Rewrite imports in 25 files and regenerate `api/controllers/mocks/*` with `go run go.uber.org/mock/mockgen`. |
| `github.com/xanzy/go-gitlab` (deprecated) | `gitlab.com/gitlab-org/api/client-go` | **Correction (implementation):** not drop-in at v1.46. Hook and project IDs became `int64` (`Atoi`→`ParseInt`), `gitlab.Bool/String`→`gitlab.Ptr`, and `NewOAuthClient` was replaced with its exact body. 7 sites in `api/utils/git/gitlab.go`. They compile and vet clean but have no live-GitLab test. |
| `github.com/golang/protobuf` (deprecated) | `google.golang.org/protobuf` | Regenerate `api/notifications/proto/*.pb.go` and `api/backup/proto/*.pb.go` from the committed `.proto` files with `protoc-gen-go` + `protoc-gen-go-grpc` via `buf` (no system `protoc` on dev machines). Service and client names stay unchanged. |
| `gopkg.in/stretchr/testify.v1` | `github.com/stretchr/testify` | Duplicate of an existing dependency (1 test file). |
| `github.com/alecthomas/template` | (removed) | Only used by `docs/docs.go`. **Correction (implementation):** a full `swag init` is *not* metadata-only, because the annotations had drifted from swagger.yaml (it would drop `POST /user/register`, add 2 routes and change 13 schemas). So only `docs.go` was ported to the v1.16.6 format. `swagger.json`/`swagger.yaml` are byte-identical, so SC-005 holds. Syncing the docs to the annotations is follow-up work (spec 006). |

## R5 – Remaining vulnerability

- With R1–R4 applied in the trial, latest govulncheck reports **1** reachable vuln:
  **GO-2026-6278**, `github.com/gorilla/websocket@v1.5.3`. The fix exists only as an untagged
  upstream commit (`v1.5.4-0.20240701034025-d67f41855da4`).
- **Decision**: pin `github.com/gorilla/websocket` to the fixed pseudo-version (or a newer
  `@main` commit). Add a `// TODO` comment in go.mod pointing to the next tag.
- **Alternative rejected**: leave it unfixed and document it. That fails SC-001, and the fixed
  commit is on the maintained upstream's main branch.
- **Tooling note**: `~/go/bin/govulncheck` built with an older Go cannot parse 1.27 stdlib
  sources. Always run `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`.

## R6 – Deferral list (FR-004, SC-006)

| Module | Current → available | Reason | Follow-up |
|---|---|---|---|
| `jinzhu/gorm` v1.9.16 | → `gorm.io/gorm` v2 | rewrite: 97 models, every query | spec 002 |
| `aws-sdk-go` v1.55.8 (EOL 2025-07-31) | → `aws-sdk-go-v2` | rewrite: different client/config model | spec 003 |
| `cloud.google.com/go/pubsub` v1.52 | → `pubsub/v2` | API rename (Topic→Publisher). **v1 support ends 2026-12-31: urgent** | spec 004 |
| `google/go-github` v17 `+incompatible` | → `go-github/v7x` | module-path change and API churn (2 files) | spec 005 |
| `berrybytes/01cloud-store` v1.0.0 | none | already the only version (public repo). Its old firestore is overridden by R2 | none |
| `option.WithCredentialsFile` (google api) | typed credential option | the replacement requires declaring the credential type, so non-service-account files would be rejected (a behavior change) | spec 007 |

govulncheck module-level (unreachable) findings left: GO-2022-0646 and GO-2022-0635 in aws-sdk-go v1 `s3crypto`.
They have no v1 fix, and spec 003 removes them.

## R7 – Lint

- **Decision**: golangci-lint **v2.15.0** (local, built with go1.27.4; image
  `golangci/golangci-lint:v2.15.0` verified to exist). There is no `.golangci.yml`, so defaults
  apply.
- The trial upgrade adds **2** staticcheck findings over baseline (69 → 71), most likely
  SA1019 deprecations (pubsub v1 / protobuf). R4 removes the protobuf one. Any remaining
  pubsub SA1019 gets a `//nolint:staticcheck // deferred: spec 004` with a reason.
- Gate: issue count on changed lines ≤ baseline (`--new-from-rev=main`).
- **Correction (implementation):** default golangci output is capped (50 per linter, 3 identical), so the
  real uncapped counts are baseline **75**, final **74**. The upgrade surfaced **18** SA1019 findings on
  unchanged lines, not 2. All 18 were fixed (`insecure.NewCredentials`, gitlab auth source) or annotated
  `//nolint:staticcheck` with a reason (grpc.DialContext resolver semantics, pubsub→spec 004,
  aws→spec 003, `option.WithCredentialsFile`→spec 007). `--new-from-rev=1d3bd24` = **0 issues**.
- The `golangci/golangci-lint:v2.15.0` image ships go1.27.2, so the Dockerfile builds on
  `golang:1.27.4-alpine` and copies only the lint binary from that image. Runtime image: `alpine:3.24` (newest 3.x that pulls).
- **T045 finding:** `.github/workflows/lint.yaml` called `BerryBytes/workflows/.github/workflows/{lint,test}.yaml@main`,
  which **do not exist** (that repo has only analysis, notifications, pre-commit and stale). So the lint workflow
  has never been able to run. Commit `db8f194` replaces them with local jobs (golangci-lint-action, `only-new-issues: true`).
  Revert it if the org would rather publish the reusable workflows.
- The Docker `lint` stage runs a full (non-diff) lint and fails on the 75 pre-existing issues, as it did before this
  feature. Fixing them is follow-up work (spec 006).

## R8 – E2E harness design

- **Decision**: `docker compose` file in `e2e/` + Go tests in `e2e/` behind `//go:build e2e`.
  Use stdlib `net/http` + `testify` (already a dependency), so no new modules are needed.
- **Boot facts verified in source**:
  - `MESSAGE_TYPE=rabbitmq` selects RabbitMQ (`api/utils/helper/queue.go`). `api.Run` fatals if
    the queue cannot connect, so RabbitMQ MUST be healthy before the app starts.
  - gRPC backup/notification dials and GCS `storage.NewClient` failures only **log**
    (`api/controllers/base.go`), so no stubs are needed. Use non-blocking dials with empty
    addresses. If a blocking dial is observed, add a tiny stub later (spec assumption).
  - `godotenv.Load()` fatals if `.env` is missing, so the runner MUST create an empty `.env` in the
    working directory.
  - Seeder creates `admin@admin.com` (admin) and roles 1–3 on every boot (`FirstOrCreate`, idempotent).
  - Health: `GET /healthz` → 200 `OK`. Root `GET /` → 200 JSON welcome. Also `/metrics`, `/swagger/`, `/docs/swagger.yaml`.
  - Auth: `Authorization: Bearer <jwt>` (or `?token=`). Login `POST /user/login`.
- **Ports**: env-overridable (`E2E_PG_PORT`, `E2E_REDIS_PORT`, `E2E_AMQP_PORT`, `E2E_API_PORT`)
  with non-default host ports (15432, 16379, 15672, 18081). The app keeps `:8081` hard-coded, so
  e2e runs the binary directly on the host and `E2E_API_PORT` is used only if the listen address
  becomes configurable. Otherwise the runner checks that 8081 is free and fails clearly.
- **Implementation outcome:** all three tags pulled (postgres 17.12, redis 8.12.0, rabbitmq 4.4.1). Cache type `redis`,
  and Redis **must** have a password (an empty `REDIS_PASSWORD` means a nil cache). RabbitMQ 4.x denies the app's
  non-durable, non-exclusive queues by default, so e2e sets `deprecated_features.permit.transient_nonexcl_queues = true`.
  **Production brokers on 4.x need the same setting.** `MODE=legacy` is required for password/JWT auth. The RabbitMQ
  healthcheck is `check_port_connectivity`. No gRPC stub is needed (an empty address fails immediately).
- **Images** (pin exact tags; the implementer confirms each one pulls): `postgres:17-alpine`,
  `redis:8-alpine`, `rabbitmq:4-management-alpine`. If a tag does not pull, use the newest
  existing tag of the same major and record it here.
- **Alternatives**: testcontainers-go (rejected by the requester's choice, and it adds a heavy
  dependency tree); running the app inside compose (slower edit loop, harder log access).

## R9 – E2E contract risk

- `CreateOrganization` refuses with **402** when `HasUserBalance` is false. A fresh database may
  have no balance for the admin user.
- **Decision**: the e2e implementer first runs the scenarios against the **baseline** (pre-upgrade)
  binary and pins the observed status codes and shapes in `contracts/e2e-api.md`. If
  organization create is blocked by balance/plan prerequisites that cannot be seeded via the
  public API, the CRUD scenario (US3-AS5) uses the personal-token resource instead
  (`POST /user/token` → `GET /user/tokens` → `DELETE /user/token/{id}`), plus profile
  update (`PUT /profile`) for the "update" step. Record which one was used.
- Non-admin user: created via `POST /user/register`. If registration requires email
  verification, set the e2e env `USER_AUTO_APPROVE=true` (an existing env flag), or else mark
  the user verified directly in Postgres from the test helper (the test owns the database).
