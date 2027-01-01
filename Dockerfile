# syntax=docker/dockerfile:1
# Go toolchain: must match go.mod `toolchain` and CI `go-version` (constitution Principle V).
# golangci/golangci-lint:v2.15.0 ships go1.27.2, so the stages build on golang:1.27.5-alpine
# and the lint stage copies the golangci-lint v2.15.0 binary (statically linked) in.
FROM golangci/golangci-lint:v2.15.0 AS golangci

FROM golang:1.27.5-alpine AS base
ENV GOTOOLCHAIN=local

WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN go mod tidy

FROM base AS lint
COPY --from=golangci /usr/bin/golangci-lint /usr/bin/golangci-lint
RUN golangci-lint run --timeout 10m0s ./...

FROM base AS test
RUN go test -v -coverprofile=cover.out ./...
RUN go tool cover -func=cover.out

FROM base AS builder
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

FROM alpine:3.24
RUN adduser -D nonroot
RUN apk add --no-cache wget pigz
WORKDIR /app
RUN chown nonroot:nonroot /app
USER nonroot
RUN touch .env
COPY --chown=nonroot:nonroot --from=builder /app/main .
COPY --chown=nonroot:nonroot --from=builder /app/docs/* ./docs/
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 CMD wget -qO- http://127.0.0.1:8081/ >/dev/null || exit 1
CMD ["./main"]
