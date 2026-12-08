SHELL := /bin/bash
export NEX_DATABASE_URL ?= postgres://nex:nex@localhost:5432/nex?sslmode=disable

GO_TOOLS := \
	github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 \
	github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0 \
	github.com/pressly/goose/v3/cmd/goose@v3.30.2 \
	github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0

.PHONY: tools gen sqlc api-gen migrate run-api run-ws run-worker test test-race lint build new-migration

tools: ## install pinned codegen + lint tools
	@for t in $(GO_TOOLS); do go install $$t; done

gen: sqlc api-gen ## all code generation

sqlc:
	sqlc generate

api-gen: ## server types from the OpenAPI contract
	oapi-codegen -generate types,chi-server,strict-server -package api -o internal/platform/api/gen.go api/openapi.yaml

migrate:
	go run ./cmd/migrate up

run-api:
	go run ./cmd/api
run-ws:
	go run ./cmd/ws
run-worker:
	go run ./cmd/worker

test:
	go test ./...
test-race: ## includes testcontainers integration tests (needs Docker)
	go test -race -count=1 ./...

lint:
	golangci-lint run

build:
	@for b in api ws worker migrate; do CGO_ENABLED=0 go build -trimpath -o bin/$$b ./cmd/$$b; done

new-migration: ## make new-migration module=identity name=create_users
	goose -dir migrations/$(module) create $(name) sql
