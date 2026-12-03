# Feature Specification: Go Version Bump, Dependency Upgrade & End-to-End Test Suite

**Feature Branch**: `chore/umesh/go-version-bump-deps-e2e`

**Created**: 2026-12-03

**Status**: Draft

**Input**: User description: "Version bump for this Golang project and package upgrades, and do
end-to-end testing. Use Spec Kit." Decisions taken with the requester: upgrade to the latest
supported Go and the latest version of every dependency *within its current major version /
module path*, swap deprecated libraries for drop-in successors, defer rewrite-class migrations;
e2e = a compose stack of real backing services and a test suite against the real built service.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Service runs on a supported, vulnerability-free toolchain (Priority: P1)

As the platform team operating 01cloud-api, we need the service built with a currently
supported language toolchain and free of known vulnerabilities in its reachable code. Today it
targets an unsupported toolchain, and the vulnerability scanner reports 98 known
vulnerabilities across the standard library and third-party packages.

**Why this priority**: Security exposure and the loss of upstream security fixes are the main
risks. Every other story depends on the service still building after this change.

**Independent Test**: Build the service and run the existing unit test suite and the
vulnerability scanner. The service builds, all existing tests pass, and the scanner reports
no reachable vulnerabilities, or only ones that are documented and justified.

**Acceptance Scenarios**:

1. **Given** the upgraded repository, **When** a developer builds the service, **Then** the build
   succeeds with the new toolchain on a clean machine.
2. **Given** the upgraded repository, **When** the existing unit tests are run, **Then** every
   test that passed before the upgrade still passes.
3. **Given** the upgraded repository, **When** the vulnerability scan is run, **Then** it reports
   zero vulnerabilities reachable from the service's code, or each remaining one is
   listed with a reason it cannot be fixed within this feature's scope.
4. **Given** the local build, the CI pipeline and the container image, **When** their toolchain
   versions are compared, **Then** all three name the same version.

---

### User Story 2 - Third-party libraries are current and maintained (Priority: P1)

As a maintainer, I need each third-party library on the newest release available in its
current major line, and each archived or deprecated library replaced by its maintained
successor. Then future security fixes are one small bump away instead of a
multi-year jump.

**Why this priority**: It is part of clearing vulnerabilities (Story 1). It also stops the
dependency drift that made this upgrade large.

**Independent Test**: List outdated direct dependencies. Only dependencies whose next version
is a deliberately deferred rewrite should remain. No archived or deprecated module should remain
where a drop-in successor exists.

**Acceptance Scenarios**:

1. **Given** the upgraded dependency manifest, **When** outdated direct dependencies are listed,
   **Then** each remaining entry appears on the documented deferral list with a reason.
2. **Given** the dependency manifest, **When** it is checked for archived or deprecated modules
   with a drop-in successor, **Then** none are present.
3. **Given** a library whose programming interface changed during the upgrade, **When** the
   calling code was adapted, **Then** the observable behavior (inputs accepted, outputs and
   errors returned) is unchanged and a unit test covers the adapted path.
4. **Given** the dependency manifest, **When** it is tidied, **Then** no changes are produced.

---

### User Story 3 - API behavior is verified end-to-end against real services (Priority: P1)

As a release owner, I need an automated suite that starts the real service against real
instances of its database, cache and message broker. The suite then exercises the HTTP API
the way a client does. That lets me confirm the upgrade did not change the API contract or
break connections to backing services.

**Why this priority**: Unit tests use mocks, so they cannot detect driver, protocol or
serialization regressions. Those are the most likely failures in a dependency upgrade.
Without this suite, Stories 1 and 2 cannot be signed off with confidence.

**Independent Test**: Run one command on a developer machine with a container runtime. The
backing services start, the service is built and started, the suite runs and reports
pass/fail, and everything is torn down.

**Acceptance Scenarios**:

1. **Given** the e2e stack is started, **When** the service boots, **Then** it connects to the
   database, applies its schema migrations, seeds the default roles and admin user, and reports
   healthy on its health endpoint.
2. **Given** a running service, **When** the seeded admin logs in with valid credentials, **Then**
   an access token is returned. **When** that token is used to read the caller's profile,
   **Then** the profile of the logged-in user is returned.
3. **Given** a running service, **When** login is attempted with a wrong password, **Then** the
   request is rejected with an authentication error and no token is issued.
4. **Given** a running service, **When** a protected endpoint is called without a token or with a
   malformed token, **Then** the request is rejected as unauthorized.
5. **Given** an authenticated user, **When** they create, read, update and delete a core
   resource (organization), **Then** each step succeeds and the final read shows the
   resource is gone.
6. **Given** an admin user, **When** they call an admin-only endpoint (list users), **Then** it
   succeeds. **Given** a non-admin user, **When** they call the same endpoint, **Then** it is
   refused.
7. **Given** a running service, **When** the API documentation and metrics endpoints are
   requested, **Then** both are served successfully.
8. **Given** a running service connected to the message broker, **When** the service starts,
   **Then** it subscribes to its event queues without errors.
9. **Given** the suite has finished, **When** it is run a second time against a fresh stack,
   **Then** it produces the same results (idempotent, no leftover state).

---

### User Story 4 - E2E suite runs automatically on every change (Priority: P2)

As a reviewer, I want the e2e suite to run automatically in CI alongside build, unit tests and
lint for every pull request. Then regressions are caught before merge, not after deployment.

**Why this priority**: The suite has value locally (Story 3). Automating it protects future
upgrades, but this upgrade does not depend on it.

**Independent Test**: Open a pull request. The CI run shows separate build, unit-test, lint and
e2e results, and a deliberately broken API response makes the e2e result fail.

**Acceptance Scenarios**:

1. **Given** a pull request to the main branch, **When** CI runs, **Then** the e2e job runs and
   its pass/fail status is reported on the pull request.
2. **Given** an e2e failure in CI, **When** the reviewer opens the job, **Then** the service logs
   and the failing test names are available.

---

### Edge Cases

- A library upgrade changes default behavior silently (for example, timeouts, TLS defaults,
  JSON field casing, time zone handling). The e2e suite and focused unit tests MUST
  detect contract-visible changes.
- An upgraded library raises its own minimum toolchain above the chosen one. Toolchain choice
  MUST be at or above every dependency's requirement.
- Two dependencies require incompatible versions of a shared transitive module (common across
  the Kubernetes, Helm, Docker and gRPC ecosystems). The upgrade MUST resolve this to a
  consistent set, or defer the offending dependency with a documented reason.
- A deprecated library's successor is not drop-in. That replacement moves to the deferral
  list instead of becoming an unplanned rewrite.
- Optional external services (cloud storage, GCP Pub/Sub, remote gRPC backup/notification
  services, SaaS VCS providers) are unavailable in the e2e environment. The service MUST still
  boot and serve the core API with them absent, as it does in production today.
- The database is slow to become ready. The e2e harness MUST wait for readiness, not fail
  on the first connection attempt.
- A port used by the e2e stack is already in use on the developer machine. Ports MUST be
  configurable.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The service MUST build and run on the latest stable supported Go release. All
  build entry points (module manifest, CI workflows, container build) MUST name that same
  version.
- **FR-002**: Every direct dependency MUST be upgraded to the latest release within its current
  major version and module path, except those on an explicit deferral list.
- **FR-003**: Archived or deprecated dependencies with a drop-in maintained successor MUST be
  replaced by that successor.
- **FR-004**: Rewrite-class migrations (ORM v1 → v2, cloud SDK v1 → v2) MUST be excluded from
  this feature and recorded as follow-up work.
- **FR-005**: The vulnerability scanner MUST report zero vulnerabilities reachable from the
  service's code, or each remainder MUST be documented with its reason and follow-up.
- **FR-006**: Where an upgraded library's interface changed, the calling code MUST be adapted
  without changing the service's public API contract (routes, methods, payload shapes,
  status codes).
- **FR-007**: All existing unit tests MUST pass after the upgrade. Adapted code paths MUST
  have unit test coverage.
- **FR-008**: The project MUST provide an e2e environment definition that starts the real
  database, cache and message broker the service needs. External SaaS dependencies MUST be
  absent or stubbed.
- **FR-009**: The project MUST provide an e2e test suite that runs against the real built
  service and covers: health, login success and failure, token-protected access (valid,
  missing, malformed token), a full create-read-update-delete cycle on a core resource,
  admin-only access control, API docs, metrics, and broker subscription at boot.
- **FR-010**: The e2e suite MUST be excluded from the default unit test run. It MUST be
  invocable with a single documented command that starts the stack, runs the tests and tears
  the stack down, even when tests fail.
- **FR-011**: The e2e suite MUST be idempotent and hermetic: it creates its own test data
  with unique identifiers and does not depend on state from earlier runs.
- **FR-012**: CI MUST run the e2e suite on pull requests to main. Service logs MUST be
  available when it fails.
- **FR-013**: Lint configuration MUST work with the upgraded linter version. Lint MUST NOT
  report new findings introduced by this feature.
- **FR-014**: Developer documentation MUST explain how to run unit tests, e2e tests and the
  vulnerability scan.

### Key Entities

- **Dependency deferral list**: each dependency deliberately not upgraded to its latest
  available version, with its current version, the blocked target, the reason (rewrite
  required, incompatible transitive set, etc.) and the follow-up owner/spec.
- **E2E environment**: the set of backing services (database, cache, message broker) and
  their readiness conditions, plus the configuration the service is started with.
- **E2E test user**: a user account created by the suite for one test run (unique email). It
  is used to verify non-admin behavior and is independent of the seeded admin.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The vulnerability scanner's count of reachable vulnerabilities goes from 98 to 0,
  or to a documented remainder with no critical/high reachable findings.
- **SC-002**: 100% of unit tests that passed before the change still pass after it.
- **SC-003**: The e2e suite covers all 9 acceptance scenarios of User Story 3 and passes
  locally and in CI.
- **SC-004**: A developer with a container runtime can run the full e2e suite with one command
  in under 10 minutes on first run (images not cached) and under 3 minutes on repeat runs.
- **SC-005**: Zero changes to the public API contract: the generated API documentation shows no
  route, method or schema differences except version metadata.
- **SC-006**: After the change, outdated direct dependencies are limited to the documented
  deferral list.

## Assumptions

- Postgres is the primary database for e2e. MySQL support is preserved in code but not
  exercised by e2e in this feature.
- RabbitMQ is the message broker for e2e (`MESSAGE_TYPE=rabbitmq`). GCP Pub/Sub is not
  exercised, because it requires cloud credentials.
- The service already tolerates missing cloud storage and remote gRPC services at startup
  (it logs warnings). E2E relies on that and does not run stub gRPC servers unless planning
  shows startup blocks without them.
- The seeded admin account (from the existing seeder) is used for admin-path tests in the
  e2e environment only.
- Developers and CI runners have Docker with Compose v2 available.
- Deferred to separate specs: `jinzhu/gorm` → `gorm.io/gorm`, `aws-sdk-go` → `aws-sdk-go-v2`,
  and any other library whose newer major version requires a module-path change and a
  non-mechanical rewrite.
