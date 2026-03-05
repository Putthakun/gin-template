.PHONY: run build test test-coverage tidy lint docker-up docker-down docker-logs env

# ── Development ───────────────────────────────────────────────────────────────

## run: start the server (reads .env automatically)
run:
	go run ./cmd/server

## build: compile to bin/server
build:
	mkdir -p bin
	go build -o bin/server ./cmd/server

## tidy: clean up go.mod / go.sum
tidy:
	go mod tidy

## env: copy .env.example to .env (only if .env doesn't exist)
env:
	@test -f .env || cp .env.example .env && echo ".env created"

# ── Testing ───────────────────────────────────────────────────────────────────

## test: run all tests with race detector
test:
	go test -v -race ./...

## test-coverage: generate HTML coverage report
test-coverage:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# ── Linting ───────────────────────────────────────────────────────────────────

## lint: run golangci-lint (install: https://golangci-lint.run/usage/install/)
lint:
	golangci-lint run ./...

# ── Docker ────────────────────────────────────────────────────────────────────

## docker-up: start all services in the background
docker-up:
	docker compose up -d

## docker-down: stop and remove containers
docker-down:
	docker compose down

## docker-logs: tail application logs
docker-logs:
	docker compose logs -f app

# ── Help ──────────────────────────────────────────────────────────────────────
help:
	@echo "Available targets:"
	@grep -E '^##' Makefile | sed 's/## /  /'
