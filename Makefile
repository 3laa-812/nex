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
check: ## what CI runs for the backend, plus the frontend gates
	$(MAKE) -C backend check
	cd frontend && pnpm lint && pnpm typecheck && pnpm test && pnpm build
