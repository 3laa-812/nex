SHELL := /bin/bash
export NEX_DATABASE_URL ?= postgres://nex:nex@localhost:5432/nex?sslmode=disable

GO_TOOLS := \
	github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 \
	github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0 \
	github.com/pressly/goose/v3/cmd/goose@v3.30.2 \
	github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0

.PHONY: tools gen sqlc api-gen migrate run-api run-ws run-worker test test-int test-race lint bench build check new-migration

SQLC := github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
GOLANGCI := github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
OAPI := github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0

tools: ## install pinned codegen + lint tools
	@for t in $(GO_TOOLS); do go install $$t; done

gen: sqlc api-gen ## all code generation

sqlc:
	go run $(SQLC) generate

api-gen: ## server types from the OpenAPI contract
	go run $(OAPI) -config api/oapi-codegen.yaml api/openapi.yaml

migrate:
	go run ./cmd/migrate up

run-api:
	go run ./cmd/api
run-ws:
	go run ./cmd/ws
run-worker:
	go run ./cmd/worker

test: ## unit tests; integration tests are behind the integration build tag
	go test -race -short ./...

test-int: ## repository tests against real Postgres (needs Docker)
	go test -race -count=1 -tags=integration ./...

test-race: test-int ## kept for existing scripts

lint:
	go run $(GOLANGCI) run

bench: ## hot-path benchmarks with allocation counts
	go test -run=^$$ -bench=. -benchmem ./internal/... | tee bench.txt

check: ## tidy, sqlc drift, lint, unit tests, integration tests
	go mod tidy -diff
	go run $(SQLC) diff
	$(MAKE) lint
	$(MAKE) test
	$(MAKE) test-int

build:
	@for b in api ws worker migrate; do CGO_ENABLED=0 go build -trimpath -o bin/$$b ./cmd/$$b; done

new-migration: ## make new-migration module=identity name=create_users
	goose -dir migrations/$(module) create $(name) sql
