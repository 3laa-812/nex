# Versions (verified 2026-12-08)

Every version below was checked against its upstream release tags on the date
above. Pins are exact. Upgrade on purpose, one row at a time, with CI green.

## Runtimes and services

| Component | Version | Notes |
|---|---|---|
| Go | 1.27.5 | `go 1.27` + `toolchain go1.27.5` in go.mod; Docker build image matches |
| Node.js | 26 LTS | `.nvmrc` = 26; `engines.node >= 26` |
| pnpm | 12.26.0 | `packageManager`; supply-chain policy on (minimumReleaseAge 1 day, build scripts denied by default) |
| PostgreSQL | 19 | `postgres:19` locally; 18.x is also fine in prod |
| Redis | 8.12 | cache, rate limits, WS tickets, presence, pub/sub fast path |
| SeaweedFS | 4.57 | local S3 (MinIO community builds stopped Oct 2025) |
| Mailpit | 1.34.1 | local SMTP + inbox UI on :8025 |
| NATS | 2.15 | B3 only (`--profile events`) |

## Backend (Go modules)

| Library | Version | Use |
|---|---|---|
| go-chi/chi | v5.5.0 | router |
| jackc/pgx | v5.13.0 | Postgres driver + pool |
| pressly/goose | v3.30.2 | migrations (per-module version tables) |
| sqlc | v1.31.1 | SQL -> Go codegen (tool) |
| oapi-codegen | v2.9.0 (+ runtime v1.10.0) | OpenAPI -> chi strict server (tool) |
| riverqueue/river | v0.51.2 | Postgres-backed jobs (add when worker lands) |
| coder/websocket | v1.8.16 | WS gateway |
| redis/go-redis | v9.24.1 | Redis client |
| golang-jwt/jwt | v5.4.0 | access tokens |
| caarlos0/env | v11.4.2 | config |
| google/uuid | v1.6.0 | UUIDv7 |
| sony/gobreaker | v2.4.0 | circuit breakers on external calls |
| nats-io/nats.go | v1.56.0 | B3 |
| go.opentelemetry.io/otel | v1.48.0 | traces (`sdk` at the same version) |
| prometheus/client_golang | v1.25.0 | metrics registry |
| testcontainers-go | v0.45.0 | integration tests |
| stretchr/testify | v1.12.1 | assertions |
| go-playground/validator | v10.30.6 | request validation (if not covered by OpenAPI) |
| getkin/kin-openapi | v0.153.0 | request validation middleware (optional) |
| golangci-lint | v2.15.0 | lint (tool) |
| go.uber.org/goleak | v1.3.0 | goroutine leak checks in tests |
| golang.org/x/image | v0.25.0 | image decode/encode and scaling for media thumbnails (M6-T3) |

In `go.mod` today: chi, pgx, goose, env, uuid, goleak, `x/sync`,
testcontainers-go, oapi-codegen/runtime, otel (+ sdk/trace), and
prometheus/client_golang. Add the rest with `go get <module>@<version>` when
the code that needs them lands. `golang.org/x/sync` stays at the version
already required by the module (`v0.25.0`); it is not a new pin.

## Frontend

| Package | Version |
|---|---|
| next / eslint-config-next | 16.5.1 |
| react / react-dom | 19.3.1 |
| typescript | 5.9.3 (see below) |
| tailwindcss / @tailwindcss/turbopack | 4.3.5 |
| next-intl | 4.16.4 |
| @tanstack/react-query | 5.108.6 |
| @tanstack/react-virtual | 3.14.32 |
| zustand | 5.1.0 |
| react-hook-form / @hookform/resolvers | 7.93.0 / 7.0.12 |
| zod | 4.6.7 |
| openapi-fetch / openapi-typescript | 0.17.0 / 7.13.0 |
| vitest | 5.1.2 |
| @playwright/test | 1.65.2 |
| msw | 3.0.9 |
| eslint / prettier | 10.16.0 / 3.10.2 |
| @fontsource-variable/bricolage-grotesque, cairo, caveat, jetbrains-mono | 5.3.1 |
| @fontsource/lalezar, aref-ruqaa | 5.3.1 |
| swagger-ui-dist (CDN on `/docs`) | 5.36.0 |

## Deliberate exceptions

- **TypeScript 5.9.3, not 7.0.x.** TS 7 is out and Next 16.5 accepts it, but
  typescript-eslint does not support TS 7 yet (`pnpm lint` fails). Move to 7
  when typescript-eslint ships support.
- **No Auth.js / NextAuth.** v5 is still `5.0.0-beta.32`. The backend owns
  identity, and the BFF holds tokens in HttpOnly cookies. See
  `frontend/src/shared/auth/README.md`.
- **@sentry/nextjs 11.24.0** is the current release but is not installed
  until an error-tracking vendor is chosen.
- **eslint 10 peer warnings** from eslint-plugin-import (via eslint-config-next)
  are cosmetic; lint runs clean.
- **SeaweedFS instead of MinIO** for local S3 (see above).
- **Self-hosted fonts (Fontsource) instead of `next/font/google`.** Same five
  families as the design system, served with unicode-range subsets; builds
  never call Google, and only the script a page uses is downloaded.
