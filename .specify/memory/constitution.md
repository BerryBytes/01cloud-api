# 01cloud-api Constitution

## Core Principles

### I. Green Baseline (NON-NEGOTIABLE)

Every commit on a feature branch MUST keep the service shippable:

- `go build ./...`, `go vet ./...` and `go test ./...` MUST pass.
- `golangci-lint run ./...` MUST report no new findings compared with the branch point.
- A change that cannot keep the baseline green MUST be split into smaller commits that each do.

Rationale: 01cloud-api is a single deployable module. One broken commit blocks every
downstream service (backup, notification, operators) that depends on its API.

### II. Supported and Secure Dependencies

- The Go toolchain MUST be a release the Go team still supports (the latest two minor versions).
- `govulncheck ./...` MUST report zero vulnerabilities reachable from our code before a
  release. Findings that cannot be fixed MUST be listed with a justification in the feature's
  `research.md`.
- Archived or deprecated modules MUST be replaced with their maintained successor whenever
  a drop-in path exists (for example, `dgrijalva/jwt-go` → `golang-jwt/jwt`,
  `golang/mock` → `go.uber.org/mock`).
- A major-version or rewrite migration (for example, `jinzhu/gorm` → `gorm.io/gorm`,
  `aws-sdk-go` → `aws-sdk-go-v2`) MUST get its own spec. It MUST NOT be bundled
  into routine upgrades.

Rationale: outdated dependencies are the largest source of security debt in this repo.
Keeping rewrites separate keeps each review small enough to reason about.

### III. Behavior Preservation

- Maintenance work (version bumps, dependency upgrades, refactors) MUST NOT change the
  public HTTP API contract: routes, methods, request and response JSON shapes, and status
  codes, as described in `docs/swagger.yaml`.
- Database schema changes MUST NOT be introduced by maintenance work. If an upstream
  library forces one, it MUST be called out in the plan and approved.
- Where an upstream API changed, the adaptation MUST keep the prior semantics (timeouts,
  error mapping, retry behavior) unless the spec says otherwise.

Rationale: the web console and CLI clients depend on the API contract. Silent behavior
drift is costlier than a visible failure.

### IV. Layered Testing

- **Unit tests** (`*_test.go` next to the code, `sqlmock` and generated mocks) MUST cover
  any code path changed to adapt to a new library API.
- **End-to-end tests** (`e2e/`, build tag `e2e`) MUST exercise the real compiled binary
  against real backing services (Postgres, Redis, RabbitMQ) started by
  `docker compose`. External SaaS (GitHub, GitLab, Bitbucket, GCP, AWS, Cloudflare,
  DockerHub) MUST be stubbed or left out, and never called from tests.
- E2E tests MUST be runnable locally with one command (`make e2e`) and MUST run in CI.
- Tests MUST be hermetic and idempotent: no reliance on pre-existing data and no shared
  state between test runs.

Rationale: mocks can't catch driver, protocol or serialization regressions from
dependency upgrades. Only a real boot against real services catches them.

### V. Reproducible, Consistent Builds

- `go.mod` `go`/`toolchain` directives, `.github/workflows/*.yaml` `go-version`, and
  `Dockerfile` base images MUST name the same Go version.
- `go mod tidy` MUST produce no diff. `go.sum` MUST be committed.
- Container base images MUST be pinned to a specific version tag. `latest` MUST NOT be used.
- New direct dependencies MUST be justified in the plan. Prefer the standard library.

Rationale: when local, CI and container toolchains drift apart, you get "works on my
machine" upgrade failures.

## Technology Constraints

- Language: Go (single module `01cloud-api`), HTTP via `gorilla/mux`, ORM `jinzhu/gorm` v1
  (Postgres primary, MySQL supported), cache Redis, messaging RabbitMQ or GCP Pub/Sub,
  gRPC clients for backup and notification services.
- API docs: swaggo annotations → `docs/`. Regenerate the docs when an annotation changes.
- Secrets come only from environment / `.env`, and are never committed (enforced by gitleaks).
- Server listens on `:8081`. The container health check depends on `GET /`.

## Development Workflow

- Use Spec Kit for non-trivial work: constitution → specify → plan → tasks → analyze →
  implement → converge. Spec artifacts live in `specs/NNN-*` and are committed with the code.
- Branches: `<type>/<author>/<topic>` (for example, `chore/umesh/go-version-bump-deps-e2e`).
- Commits follow Conventional Commits as enforced by `commitlint.config.cjs` (header ≤ 72
  chars, lowercase type). Dependency changes use `build(deps): ...`.
- Commit after each completed task phase. Each commit satisfies Principle I.
- PRs use `.github/PULL_REQUEST_TEMPLATE.md`. They require CODEOWNERS review and green CI
  (build, unit test, lint, e2e).

## Governance

This constitution supersedes other conventions in this repository where they conflict.
Amendments follow these rules:

- Amendments are made via `/speckit-constitution` in a PR that states the version bump and
  rationale.
- Versioning: MAJOR = principle removed or redefined; MINOR = principle or section added or
  materially expanded; PATCH = wording or clarification.
- Every `plan.md` MUST include a Constitution Check that names each principle as PASS or
  justified deviation. `/speckit-analyze` treats constitution conflicts as CRITICAL.

**Version**: 1.0.0 | **Ratified**: 2026-12-03 | **Last Amended**: 2026-12-03
