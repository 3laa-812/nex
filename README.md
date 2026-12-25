# NEX: your next step

The Career Proof Network: students prove their skills with verified work,
mentors guide and review, and employers (later) hire on evidence.

```
nex/
├── backend/    Go 1.27 modular monolith: api, ws, worker, migrate (Postgres 19, Redis 8)
├── frontend/   Next.js 16.5 + React 19.3, next-intl (ar default, RTL), Tailwind 4
├── deploy/     local docker compose (Postgres, Redis, SeaweedFS S3, Mailpit, NATS*)
├── docs/       VERSIONS.md, ADRs, AGENT_BACKEND_PROMPT.md
└── .github/    CI per app (path-filtered)
```

## Run it locally

Requires Go 1.27.4, Node 26 LTS, pnpm 12.26 (`corepack enable`) and Docker.

```bash
make up                         # Postgres, Redis, SeaweedFS, Mailpit
cd backend && cp .env.example .env && set -a && . ./.env && set +a
go mod tidy                     # first time only: creates go.sum
make migrate && make run-api    # http://localhost:8080/readyz
cd ../frontend && cp .env.example .env.local
pnpm install && pnpm dev        # http://localhost:3000 → /ar
```

Mailpit inbox: http://localhost:8025. S3 endpoint: http://localhost:8333.

## Design docs

- Backend system design: https://claude.ai/code/artifact/cf9a8ce9-2637-484a-8000-06db1a0dfbf4
- Frontend system design v2: https://claude.ai/code/artifact/016238ab-18b1-4d8c-b033-aaafb7708503
- FRD: https://claude.ai/code/artifact/f2c93bbb-59d9-4692-8545-d8261d32121d
- NEX Design System: https://claude.ai/code/artifact/11233ffd-f515-4685-947e-acfebf6a3044

## Design system

NEX Spark v1.0.0 lives in the frontend: `frontend/DESIGN.md` (rules),
`frontend/src/shared/ui/tokens/` (tokens.css + tokens.json, copied from the
design system), and `@/shared/ui` (components). Live reference page:
http://localhost:3000/en/design-system (and `/ar/design-system`).

## Contract

`backend/api/openapi.yaml` is the single API contract. Backend generates
server types from it (`make api-gen`); the frontend generates its client
types from it (`pnpm api:gen`). CI fails if either side drifts.

The API serves Swagger UI at `/docs` and the raw contract at
`/docs/openapi.yaml`. Both are public and read from the embedded spec.
