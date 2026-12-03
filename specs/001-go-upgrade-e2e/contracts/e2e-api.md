# Contract: HTTP API surface covered by the E2E suite

**Source of truth**: `docs/swagger.yaml` + handlers in `api/controllers/`. The values below were
**pinned against the baseline binary** (commit `1d3bd24`, Go 1.22 deps) on 2026-12-03 with
`e2e/run.sh` (research R9). The upgraded binary MUST produce identical results (Principle III).

**Runtime assumptions (pinned):**

- `MODE=legacy`. Only legacy mode does password login and `Authorization: Bearer <jwt>` auth on
  `setAuth` routes. The default mode trusts an upstream `X-Email` header and ignores the password.
- No `X-API-VERSION` header, which the API treats as `v2`. Success bodies are the envelope
  `{"success":1,"message":"Success","data":...}` (list endpoints add `count`, `page`, `size`).
- Errors (`responses.ERROR`) are `{"success":0,"message":"<text>"}` with **no `data` key** and
  **no `error` key**. The suite asserts the status code and this shape, never the message text,
  because some messages come from libraries (e.g. the JWT parser) and may change wording.

| # | Scenario (spec ref) | Request | Expected (pinned on baseline) |
|---|---|---|---|
| C1 | Health (US3-AS1) | `GET /healthz` | 200, body `OK` |
| C2 | Root (US3-AS1) | `GET /` | 200, `Content-Type: application/json`, JSON string `"Welcome To This 01Cloud API"` |
| C3 | Login ok (US3-AS2) | `POST /user/login` `{"email","password"}` (seeded admin) | 200, JWT at **`data.token`**, user at `data.user` (`data.user.email` == login email) |
| C4 | Profile (US3-AS2) | `GET /profile` with C3 token | 200, `data.email` == login email, `data.is_admin` true |
| C5 | Login bad password (US3-AS3) | `POST /user/login` wrong password | **422**, error envelope, no token in the body (baseline message: `Incorrect Password`) |
| C6 | No token (US3-AS4) | `GET /profile` no header | 401, error envelope (baseline message: `invalid token`) |
| C7 | Malformed token (US3-AS4) | `GET /profile` `Bearer not.a.jwt` | 401, error envelope (baseline message: `invalid token`) |
| C8 | Non-admin user (US3-AS6 setup) | (a) `POST /user/register` `{"email"}` only; (b) user row inserted by the test, then `POST /user/login` | (a) **422** error envelope (baseline message: `required FirstName`); (b) 200, `data.user.is_admin` false. See note C8 |
| C9 | Admin list users (US3-AS6) | `GET /users` admin token | 200, `data` is a list containing the admin and the C8 user, `count` == list length |
| C10 | Non-admin list users (US3-AS6) | `GET /users` C8 user token | **401** error envelope (baseline message: `you are not authorized to use this api`) |
| C11 | CRUD (US3-AS5) | **Organization** (R9 decision): admin `POST /organizationPlan` → user `POST /organization` → `GET` → `PUT` → `GET` → `DELETE` → `GET`, `GET /organizations` | plan **201**; create **201** with `data.organization` and an org-scoped `data.token` (used for the rest); read 200 reflects create; update 200 and read reflects the new name/description; delete **200** (`success` 1); read-after-delete **404** error envelope; owner's `/organizations` no longer lists it |
| C12 | Docs (US3-AS7) | `GET /docs/swagger.yaml` | 200, body contains `swagger:` |
| C13 | Metrics (US3-AS7) | `GET /metrics` | 200, body contains `go_goroutines` |
| C14 | Broker subscription (US3-AS8) | after boot | `/api/queues` on the RabbitMQ management API shows a consumer on each of `build-workflow-status`, `create-cluster-status`, `created-template-storage`, `post-create-environment`, `external-secret-status`, `external-secret-sync-status`, `error-queue`, and the app log has no `Error subscribing to queue` / `Failed to re-subscribe to queue`. See note C14 |
| C15 | Idempotency (US3-AS9) | run the suite twice on fresh stacks | identical pass set (verified: 3 consecutive runs, 13/13 tests each) |

## Notes

**C8: why the non-admin user is not created through `/user/register`.** On the baseline,
`CreateUser` validates the body, then calls Google reCAPTCHA (`VerifyCaptcha`, external SaaS,
which Principle IV forbids from tests). It then reads `/data/admin/setting.json` for quotas
(`config.Quotas` on a nil config panics when the file is missing) and sends a verification
email over gRPC. `/user/new` and the non-legacy `X-Email` login have the same config-file
dependency. So the suite (a) pins the register route's validation path, which returns before any
outbound call, and (b) provisions the non-admin user directly in the test-owned database (verified,
active, non-admin, quotas `{"user_project":1,"user_organization":1}`, bcrypt password). It then
logs in through the API (research R9 fallback). `USER_AUTO_APPROVE` only affects the demo-request flow
(`POST /user-invite-request`, which also calls reCAPTCHA), not registration.

**C11: why organization CRUD works on a fresh database.** `HasUserBalance` returns true when the
user has no payment history, so there is no 402. Org creation needs `organization_plan_id != 0`
(created by the admin through the API) and a per-user org quota, taken from `users.quotas` (set on
the C8 user). The seeded admin has quota 0 and cannot create organizations.

**C14: RabbitMQ 4.x needs a broker setting.** The API declares non-durable, non-exclusive queues
(`QueueDeclare(name, false, false, false, false, nil)`). RabbitMQ 4.x denies that deprecated
feature (`transient_nonexcl_queues`) by default. The broker then closes the connection and every
subscription logs `Error subscribing to queue ...` (observed on baseline with stock
`rabbitmq:4-management-alpine`). The e2e broker permits it via `e2e/rabbitmq/90-e2e.conf`
(`deprecated_features.permit.transient_nonexcl_queues = true`). Production brokers on 4.x need the
same setting, or the app needs durable queues (a behavior change, out of scope).
