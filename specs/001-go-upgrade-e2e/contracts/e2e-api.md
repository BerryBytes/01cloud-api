# Contract: HTTP API surface covered by the E2E suite

**Source of truth**: `docs/swagger.yaml` + handlers in `api/controllers/`. Status codes marked
**(pin)** MUST be confirmed against the **baseline** (pre-upgrade) binary before the suite is
finalized (research R9). The upgraded binary MUST then produce identical results (Principle III).

All authenticated calls send `Authorization: Bearer <token>`. Errors are JSON `{"error": "..."}`
via `responses.ERROR`.

| # | Scenario (spec ref) | Request | Expected |
|---|---|---|---|
| C1 | Health (US3-AS1) | `GET /healthz` | 200, body `OK` |
| C2 | Root (US3-AS1) | `GET /` | 200, JSON string `"Welcome To This 01Cloud API"` |
| C3 | Login ok (US3-AS2) | `POST /user/login` `{"email","password"}` (seeded admin) | 200, JSON containing a non-empty JWT token field **(pin field name)** |
| C4 | Profile (US3-AS2) | `GET /profile` with C3 token | 200, profile email == login email |
| C5 | Login bad password (US3-AS3) | `POST /user/login` wrong password | 4xx **(pin: 422 expected)**, no token |
| C6 | No token (US3-AS4) | `GET /profile` no header | 401 |
| C7 | Malformed token (US3-AS4) | `GET /profile` `Bearer not.a.jwt` | 401 |
| C8 | Register non-admin (US3-AS6 setup) | `POST /user/register` unique email | 2xx **(pin)** |
| C9 | Admin list users (US3-AS6) | `GET /users` admin token | 200, JSON list |
| C10 | Non-admin list users (US3-AS6) | `GET /users` C8 user token | 401/403 **(pin)** |
| C11 | CRUD (US3-AS5) | Organization `POST/GET/PUT/DELETE /organization`, or the token+profile fallback (R9) | create 2xx, read reflects create, update reflects change, delete 2xx, read-after-delete 404 or absent |
| C12 | Docs (US3-AS7) | `GET /docs/swagger.yaml` | 200, body contains `swagger:` |
| C13 | Metrics (US3-AS7) | `GET /metrics` | 200, body contains `go_goroutines` |
| C14 | Broker subscription (US3-AS8) | after boot | the app log has no `Error subscribing to queue`, and the RabbitMQ management API (`/api/queues`) lists the subscribed queues **(pin names from `api/utils/constants`)** |
| C15 | Idempotency (US3-AS9) | run the suite twice on fresh stacks | identical pass set |
