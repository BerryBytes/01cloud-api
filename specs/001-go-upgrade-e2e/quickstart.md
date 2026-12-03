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

## 3. CI (US4)

Open a PR to `main`. The `CI` workflow shows `build-and-test` and `e2e` jobs (lint runs in the
separate `1. Lint Workflow` on push). When
`e2e` fails, it uploads `e2e/.artifacts/` (API log and compose logs).

## 4. Contract unchanged (SC-005)

```bash
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init && git diff --stat docs/
#   → only generator/version metadata changes, no route or schema changes
```
