# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

> Note: Historical changelog entries prior to version 1.6.58 can be found in the `CHANGELOG/` directory.

## [Unreleased]

### Changed
- Go toolchain upgraded from 1.22 to **1.27.4** (go.mod, CI and Dockerfile kept in sync).
- All modules upgraded to their latest release within their current major version.
- Replaced deprecated or archived modules: `dgrijalva/jwt-go` → `golang-jwt/jwt/v5` (v3 error
  messages kept on 401 responses), `golang/mock` → `go.uber.org/mock`, `xanzy/go-gitlab` →
  `gitlab.com/gitlab-org/api/client-go`, `docker/docker` → `moby/go-archive`, `golang/protobuf` →
  `google.golang.org/protobuf` (protos regenerated), and dropped `alecthomas/template` and `gopkg.in/stretchr/testify.v1`.
- Dockerfile builds on `golang:1.27.4-alpine`, lints with golangci-lint v2.15.0, and runs on `alpine:3.24`.

### Added
- End-to-end test suite (`make e2e`): a docker-compose stack with Postgres, Redis and RabbitMQ, and
  the real API binary exercised across 13 HTTP scenarios. It runs in CI on pull requests.
- `make vuln` (govulncheck) target and CI step.
- GitHub Spec Kit scaffolding (`.specify/`, `specs/001-go-upgrade-e2e/`).

### Fixed
- govulncheck reachable vulnerabilities: 98 → 0 (gorilla/websocket pinned to its upstream fix).
- Bitbucket client constructor errors are now returned instead of causing a nil-pointer panic.
- The "1. Lint Workflow" referenced reusable workflows that do not exist. It now runs lint and tests locally.

### Deferred (see `specs/001-go-upgrade-e2e/research.md` § R6)
- `cloud.google.com/go/pubsub` v1 → v2. **v1 support ends 2026-12-31.**
- `jinzhu/gorm` → `gorm.io/gorm`, `aws-sdk-go` → v2, `google/go-github` module-path upgrade.

### Operational notes
- RabbitMQ 4.x brokers need `deprecated_features.permit.transient_nonexcl_queues = true`, because
  the API declares non-durable, non-exclusive queues.

## [1.6.58] - 2024-03-27

### Added
- Implemented project validation API

### Changed
- Updated base URL references
- Updated file path for configs to `/data/public`

### Fixed
- Fixed cronjob create issue
- Fixed routing override and refactored related logic
- Fixed Cronjob logs retrieval
- Resolved nil pointer dereference on `injectSecretPatcherEnvs`
- Fixed access modes (now set to RWO or RWX, avoiding 'none')
- Fixed download kubeconfig file functionality
- Resolved vcluster validate API endpoint
- Addressed nil pointer for env cluster checks
