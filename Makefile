.PHONY: up down migrate api web check

up: ## start local Postgres, Redis, SeaweedFS (S3), Mailpit
	docker compose -f deploy/local/compose.yaml up -d --wait
down:
	docker compose -f deploy/local/compose.yaml down
migrate:
	$(MAKE) -C backend migrate
api:
	$(MAKE) -C backend run-api
web:
	cd frontend && pnpm dev
check: ## what CI runs
	cd backend && go vet ./... && go test ./...
	cd frontend && pnpm lint && pnpm typecheck && pnpm test && pnpm build
