# Quickstart: validating feature 001

## Prerequisites

- Go ≥ 1.21 with `GOTOOLCHAIN=auto` (the default). The `toolchain go1.27.4` line downloads 1.27.4.
- Docker with Compose v2.
- Access to the private module `github.com/berrybytes/01cloud-store` (git credentials / `GOPRIVATE`).

## 1. Toolchain and dependencies (US1, US2)

```bash
go version                        # inside the repo → go1.27.4
go build ./... && go vet ./...    # pass
go test ./...                     # pass, same packages as before
go mod tidy && git diff --exit-code go.mod go.sum            # no diff
go run golang.org/x/vuln/cmd/govulncheck@latest ./...        # "No vulnerabilities found."
go list -m -u -f '{{if and (not .Indirect) .Update}}{{.Path}}{{end}}' all
#   → only modules listed in research.md § R6
grep -nE 'go-version|golang:|golangci-lint:' .github/workflows/*.yaml Dockerfile   # all 1.27.4 / v2.15.0
golangci-lint run --new-from-rev=main ./...                  # no new issues
```

## 2. End-to-end suite (US3)

```bash
make e2e          # compose up → build → boot → tests → logs → compose down
```

Expected: every scenario in [contracts/e2e-api.md](contracts/e2e-api.md) passes. The stack is
removed afterward (`docker compose -f e2e/docker-compose.yml ps` is empty).

To reproduce a failure, run `E2E_KEEP=1 make e2e` to leave the stack up, then read
`e2e/.artifacts/api.log`.

Run it twice in a row. The results must be identical (C15).

`make e2e` wraps `bash e2e/run.sh`, which you can also run directly. It needs `docker`
(Compose v2), `go` and `curl`, and port 8081 must be free (the API port is hard-coded, so the
script fails fast if 8081 is busy). Other ports: `E2E_PG_PORT` (15432), `E2E_REDIS_PORT` (16379),
`E2E_AMQP_PORT` (15672), `E2E_RABBIT_MGMT_PORT` (25672). Artifacts in `e2e/.artifacts/`:
`api.log`, `compose.log`, `test.log`.

### Measured timings (SC-004: < 10 min cold, < 3 min warm)

| Binary | Run | Condition | Wall time | API healthy after | Result |
|---|---|---|---|---|---|
| baseline `1d3bd24` (Go 1.22) | 1 | cold: the 3 images removed first (pulled during the run), `go clean -cache` | 38 s | 35 s | 13/13 PASS |
| baseline `1d3bd24` (Go 1.22) | 2 | warm | 18 s | 12 s | 13/13 PASS |
| baseline `1d3bd24` (Go 1.22) | 3 | warm | 14 s | 9 s | 13/13 PASS |
| upgraded `bfa28f8` (Go 1.27.4) | 1 | warm | 13 s | – | 13/13 PASS |
| upgraded `bfa28f8` (Go 1.27.4) | 2 | warm | – | – | 13/13 PASS |
| upgraded `bfa28f8` (Go 1.27.4) | 3 | warm | – | – | 13/13 PASS |

Measured on a developer Linux machine with Docker 29 / Compose v2.29.1. The go module cache was
warm in every run. A first run on a fresh machine also downloads modules, which adds time.

## 3. CI (US4)

Open a PR to `main`. The `CI` workflow shows `build-and-test` and `e2e` jobs (lint runs in the
separate `1. Lint Workflow` on push). When
`e2e` fails, it uploads `e2e/.artifacts/` (API log and compose logs).

## 4. Contract unchanged (SC-005)

```bash
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init && git diff --stat docs/
#   → only generator/version metadata changes, no route or schema changes
```
