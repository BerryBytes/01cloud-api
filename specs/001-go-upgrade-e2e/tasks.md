---
description: "Tasks for 001 – Go version bump, dependency upgrade & e2e suite"
---

# Tasks: Go Version Bump, Dependency Upgrade & End-to-End Test Suite

**Input**: `specs/001-go-upgrade-e2e/` (plan.md, spec.md, research.md, data-model.md, contracts/e2e-api.md, quickstart.md)

**Tests**: Requested. FR-007 requires unit tests for adapted paths, and FR-009 requires the e2e suite.

**Workstreams (disjoint file ownership, run in parallel by separate teammates)**:

- **WS-A** (deps): `go.mod`, `go.sum`, `api/**`, `docs/**`
- **WS-B** (e2e): `e2e/**` only. MUST NOT touch go.mod (stdlib + testify only).
- **WS-C** (build/CI): `Dockerfile`, `Makefile`, `.github/workflows/**`, `README.md`, `.gitignore`

**Commit rule (Principle I)**: each commit leaves `go build ./... && go vet ./... && go test ./...`
green. Use Conventional Commits with a header ≤ 72 chars.

## Format: `[ID] [P?] [Story] Description`

---

## Phase 1: Setup

- [X] T001 Record the baseline in `specs/001-go-upgrade-e2e/research.md` § Baseline: confirm the build/vet/test pass on Go 1.22 and save `golangci-lint run ./...` output to `specs/001-go-upgrade-e2e/.baseline-lint.txt` (WS-A)
- [X] T002 [P] Add `e2e/.artifacts/` and `cover.out` to `.gitignore` (WS-C)

---

## Phase 2: Foundational

- [X] T003 Set `go 1.27` and `toolchain go1.27.4` in `go.mod` with no dependency changes. Confirm build/vet/test pass under go1.27.4. Commit `build(go): bump toolchain to go1.27.4` (WS-A, blocks T005+)

**Checkpoint**: the repository builds on the new toolchain. WS-B and WS-C can start as soon as T003 lands (WS-B may also start on the baseline immediately).

---

## Phase 3: User Story 1 – Supported, vulnerability-free toolchain (P1) 🎯 MVP

**Goal**: Go 1.27.4 everywhere and govulncheck reporting 0 reachable vulnerabilities.
**Independent test**: quickstart.md § 1. Build, vet and tests pass, `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` reports no vulnerabilities, and the Go version is identical across go.mod, CI and the Dockerfile.

### Implementation (WS-A, sequential – same files)

- [X] T004 [US1] Run `go get -t -u ./...` and `go mod tidy` in `go.mod`/`go.sum` (research R2)
- [X] T005 [US1] Replace `docker/docker/pkg/archive` with `github.com/moby/go-archive` (+`/compression.Gzip`) in `api/utils/helper/file_utils.go` and `api/controllers/plugin_controller.go` (research R3)
- [X] T006 [US1] Replace `docker/docker/pkg/fileutils.CopyFile` with a local `copyFile(src, dst string) (int64, error)` in `api/utils/storage/storage_helper.go`. Drop `github.com/docker/docker` from `go.mod`
- [X] T007 [P] [US1] Unit test for `copyFile` (content copied, byte count returned, error on a missing source) in `api/utils/storage/storage_helper_test.go`
- [X] T008 [US1] Adapt `v1api.Query`/`QueryRange` to 4 return values (37 sites) in `api/utils/prometheus/prometheus_helper.go`
- [X] T009 [US1] Handle the `bitbucket.NewOAuthbearerToken` error (return it from `NewBitBucket`/`BitBucketLogin`, 3 sites) in `api/utils/git/bitbucket.go`
- [X] T010 [US1] Replace `AppendHeader("token", …)` with `Set("token", …)` (2 sites) in `api/controllers/cicd_receiver.go`
- [X] T011 [US1] Pin `github.com/gorilla/websocket` to the GO-2026-6278 fix pseudo-version (or newer `@main`) in `go.mod`, with a comment pointing at the next tag (research R5)
- [X] T041 [P] [US1] Unit test: `CreateTarFile` then untar round-trip preserves files and contents, in `api/utils/helper/file_utils_test.go`
- [X] T042 [P] [US1] Unit test: a prometheus helper (e.g. `GetAvailableSizeInPVC`) against an `httptest.Server` that serves a canned `/api/v1/query` response, asserting the parsed result, in `api/utils/prometheus/prometheus_helper_test.go`
- [X] T043 [P] [US1] Unit test: `NewBitBucket` returns a usable client or a non-nil error (never a nil client with nil error), in `api/utils/git/bitbucket_test.go`
- [X] T044 [P] [US1] Unit test: the CI webhook notifier sends exactly one `token` header with the configured value to an `httptest.Server`. Extract a small `sendWebhook(url, token string, payload any) error` helper if that is needed for testability, in `api/controllers/cicd_receiver.go` + `api/controllers/cicd_receiver_test.go`
- [X] T012 [US1] Gate: build, vet, test, `go mod tidy` with no diff, and govulncheck@latest = 0. Commit `build(deps): upgrade all modules within major versions`

**Checkpoint**: US1 is shippable on its own.

---

## Phase 4: User Story 2 – Maintained libraries only (P1)

**Goal**: no archived or deprecated module that has a drop-in successor. Outdated direct deps are limited to the deferral list.
**Independent test**: `go list -m -u` direct updates ⊆ research R6, and the deprecated-module query returns only R6 entries.

### Implementation (WS-A, after T012)

- [X] T013 [US2] Migrate `github.com/dgrijalva/jwt-go` → `github.com/golang-jwt/jwt/v5`, keeping claim names, HS256 and expiry behavior, in `api/auth/token.go`
- [X] T014 [P] [US2] Unit tests for the token round trip: create → extract IDs, expired token rejected, wrong signing method rejected, malformed token rejected. In `api/auth/token_test.go`
- [X] T015 [US2] Migrate `github.com/golang/mock` → `go.uber.org/mock` in all `api/**/*_test.go` imports. Regenerate `api/controllers/mocks/*` with `go run go.uber.org/mock/mockgen@latest` (sources per the `Makefile` `mock-dev` target and the mock file headers)
- [X] T016 [P] [US2] Migrate `github.com/xanzy/go-gitlab` → `gitlab.com/gitlab-org/api/client-go` (import path only) in `api/utils/git/`
- [X] T017 [P] [US2] Replace `gopkg.in/stretchr/testify.v1` with `github.com/stretchr/testify` in the one test file under `api/` that imports it
- [X] T018 [US2] Regenerate `api/notifications/proto/*.pb.go` and `api/backup/proto/*.pb.go` from the committed `.proto` files with current `protoc-gen-go` + `protoc-gen-go-grpc` (via `buf`, no system protoc). Keep the client/server symbol names that `api/utils/grpc/` uses. This removes `github.com/golang/protobuf`
- [X] T019 [US2] Regenerate `docs/` with `go run github.com/swaggo/swag/cmd/swag@v1.16.6 init`. This removes `alecthomas/template`. Verify the route/schema diff is empty (SC-005)
- [X] T020 [US2] Add `//nolint:staticcheck // deferred: spec 004` only where SA1019 fires for pubsub v1 in `api/utils/helper/pubsub_client.go`. Confirm `golangci-lint run --new-from-rev=main ./...` shows no new issues versus `.baseline-lint.txt`
- [X] T021 [US2] Gate: build, vet, test, tidy, and govulncheck=0. Outdated direct deps ⊆ research R6 (data-model.md `DependencyDeferralEntry.module`). Commit `build(deps): replace deprecated modules with maintained forks`

---

## Phase 5: User Story 3 – API verified end-to-end against real services (P1)

**Goal**: one command boots Postgres, Redis, RabbitMQ and the real binary, then runs contract checks C1–C15.
**Independent test**: `make e2e` passes twice in a row and tears everything down (quickstart.md § 2).

### Implementation (WS-B, parallel with WS-A; develop against baseline, re-run on WS-A result)

- [X] T022 [P] [US3] Create `e2e/docker-compose.yml`: postgres, redis, rabbitmq with pinned images, healthchecks and env-overridable host ports, per data-model.md `E2EEnvironment.services`. Project name `cloud01e2e`. Confirm every image tag pulls, and record any substitutions in research.md R8
- [X] T023 [P] [US3] Create `e2e/.env.e2e` with data-model.md `E2EEnvironment.appConfig`. Generate `API_SECRET` per run in run.sh, not in the file
- [X] T024 [US3] Create `e2e/run.sh` (bash, `set -euo pipefail`): `compose down -v` → `up -d --wait` → `go build -o e2e/.artifacts/api .` → create an empty `.env` in the run dir → start the binary in the background with the env, logging to `e2e/.artifacts/api.log` → poll `/healthz` (timeout 60s) → `go test -tags e2e -count=1 -v ./e2e/...` (fail fast if :8081 is busy, data-model.md Known limitation) → `trap` that always kills the app, dumps `compose logs` to `e2e/.artifacts/compose.log` and runs `down -v` unless `E2E_KEEP=1`. Exit with the test status
- [X] T025 [US3] Create `e2e/main_test.go` (`//go:build e2e`, package `e2e`): base URL from `E2E_BASE_URL` (default `http://127.0.0.1:8081`), JSON request helpers, `login(email,pw)`, and the unique test-user factory per data-model.md `E2ETestUser.email`, `E2ETestUser.password`
- [X] T026 [US3] Run each scenario manually against the **baseline** binary (git stash, or a worktree of `main`) and pin the observed status codes, field names and queue names into `specs/001-go-upgrade-e2e/contracts/e2e-api.md` (every "(pin)" marker). Choose organization vs the token/profile fallback for C11 (research R9)
- [X] T027 [P] [US3] `e2e/health_test.go`: C1, C2, C12, C13
- [X] T028 [P] [US3] `e2e/auth_test.go`: C3, C4, C5, C6, C7
- [X] T029 [P] [US3] `e2e/admin_test.go`: C8, C9, C10
- [X] T030 [P] [US3] `e2e/crud_test.go`: C11
- [X] T031 [P] [US3] `e2e/platform_test.go`: C14 (RabbitMQ management API `/api/queues` with e2e creds, plus a log scan of `e2e/.artifacts/api.log` for `Error subscribing to queue`)
- [X] T032 [US3] Run `e2e/run.sh` twice on the baseline and twice on the WS-A result. Both must pass (C15) and be under the SC-004 time budget. Record the timings in `specs/001-go-upgrade-e2e/quickstart.md`. Commit `test(e2e): add docker-compose backed end-to-end suite`

---

## Phase 6: User Story 4 – E2E runs in CI (P2)

**Goal**: every PR to main runs build, unit tests and e2e on Go 1.27.4.
**Independent test**: the PR shows an `e2e` job, and a failure uploads `e2e/.artifacts/`.

### Implementation (WS-C, parallel with WS-A/WS-B)

- [X] T033 [P] [US4] Add an `e2e` target (`bash e2e/run.sh`) and a `vuln` target (`go run golang.org/x/vuln/cmd/govulncheck@latest ./...`) to `Makefile`, and list them in `help`
- [X] T034 [P] [US1] Update `Dockerfile`: base/lint stage `golangci/golangci-lint:v2.15.0` (lint flags valid for v2). Builder stage on Go 1.27.4 (the `golang:1.27.4-alpine` or lint image toolchain, confirmed to report go1.27.4). Runtime `alpine:<latest existing 3.x>` pinned. Keep the existing stages, the nonroot user and the HEALTHCHECK. Verify `docker build --target builder .` succeeds (private-module SSH permitting)
- [X] T035 [US4] Update `.github/workflows/ci.yaml`: `go-version: '1.27.4'` (or `go-version-file: go.mod`). Add a `vuln` step. Add an `e2e` job (`needs: build-and-test`, ubuntu-latest has Docker) that runs `make e2e` and uploads `e2e/.artifacts/` with `if: failure()`. Configure private-module access as the existing jobs do
- [X] T045 [P] [US4] Check the Go/golangci-lint version that `BerryBytes/workflows/.github/workflows/lint.yaml@main` uses (via `gh api`). If it is older than go1.27-capable golangci-lint v2.15, record this in `specs/001-go-upgrade-e2e/research.md` R7 as a required org-repo change. This repo cannot fix it
- [X] T036 [P] [US4] Update `README.md` with a "Testing" section covering unit tests, `make e2e` (prereqs, ports, `E2E_KEEP`) and `make vuln` (FR-014)

---

## Phase 7: Polish & Cross-Cutting

- [X] T037 Merge the WS-B/WS-C branches into the feature branch and run the full quickstart.md §§ 1, 2, 4 on the combined tree
- [X] T038 Update `CHANGELOG.md` with the Go/dependency upgrade, deprecated-module swaps, e2e suite and the deferral list (link research R6)
- [X] T039 Remove the Sync Impact Report comment from `.specify/memory/constitution.md` if present. Commit the spec-kit scaffolding and `specs/001-go-upgrade-e2e/`
- [X] T040 Run `/speckit-converge` and resolve any appended tasks

---

## Dependencies & Execution Order

- T001 → T003 → T004…T012 (US1) → T013…T021 (US2), all sequential in WS-A. T007 and T014 are [P] test files.
- WS-B (T022–T032) is independent of WS-A until T032's second pass, which needs T021.
- WS-A test tasks T041–T044 come after T005/T008/T009/T010 respectively, before T012.
- WS-C (T002, T033–T036, T045) is independent. T034 needs T003's version decision only.
- T037–T040 come after all workstreams.

### Story order

US1 (MVP) → US2 → US3 → US4 by priority. US3 and US4 can be built in parallel with US1/US2.

## Parallel Example

```text
Teammate "deps" (WS-A): T001, T003–T021, T041–T044
Teammate "e2e"  (WS-B): T022–T032   (own git worktree, new files only)
Teammate "ci"   (WS-C): T002, T033–T036, T045 (own git worktree)
Lead: T037–T040 after all three report back
```

## Implementation Strategy

MVP = Phase 1–3 (US1): the security exposure is removed with a minimal mechanical diff. Then
US2 (hygiene), US3 (confidence), and US4 (automation), with a commit at each checkpoint.

## Phase 8: Convergence

- [X] T046 CRITICAL: Add unit tests for the adapted GitLab client in `api/utils/git/gitlab_test.go` against an `httptest.Server`. Cover: `newGitlabOAuthClient` sends `Authorization: Bearer <token>`; hook create/delete parses int64 hook IDs; a non-numeric hook/repo ID returns an error. Per Constitution IV (partial)
- [X] T047 CRITICAL: Add a unit test for `GRPCConnection` in `api/utils/grpc/grpc_connection_test.go`. Dial an in-process gRPC server on a localhost listener with insecure transport credentials and check that a health RPC succeeds. Per Constitution IV (partial)
- [X] T048 Change the `Makefile` `mock-dev` target to `go run go.uber.org/mock/mockgen@v0.6.0` so regenerated mocks never reintroduce `github.com/golang/mock`. Per FR-003 (partial)
- [X] T049 Pin the e2e images in `e2e/docker-compose.yml` to the exact versions verified in research R8 (postgres 17.12, redis 8.12.0, rabbitmq 4.4.1 management-alpine variants), confirm each pulls, and re-run `make e2e`. Per Constitution V (partial)
- [X] T050 Review and remove the dead mock `api/controllers/mocks/session_mock.go` (its source `SessionInterface` no longer exists and it has no references). Run the build/vet/test gate. Per plan R4 (unrequested)
