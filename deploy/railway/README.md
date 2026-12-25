# Railway deployment guide for NEX backend

This guide deploys the existing Go backend without changing its architecture.

## Architecture

- `nex-api`: public HTTP API.
- `nex-worker`: background jobs and outbox processing. Internal only.
- `nex-ws`: public WebSocket gateway.
- PostgreSQL: Railway managed database.
- Redis: Railway managed cache and pub/sub.
- One-off migration command: `migrate up`.

## Build configuration

All services use one Dockerfile at `/backend/Dockerfile` with a `BINARY` build argument.

| Service | Root directory | Dockerfile | Build argument |
|---|---|---|---|
| `nex-api` | `/backend` | `/Dockerfile` | `BINARY=api` |
| `nex-worker` | `/backend` | `/Dockerfile` | `BINARY=worker` |
| `nex-ws` | `/backend` | `/Dockerfile` | `BINARY=ws` |
| migration job | `/backend` | `/Dockerfile` | `BINARY=migrate` |

Invalid `BINARY` values fail the Docker build.

## Runtime commands

- `nex-api`: default image entrypoint (`/app`). No command override.
- `nex-worker`: default image entrypoint (`/app`). No command override.
- `nex-ws`: default image entrypoint (`/app`). No command override.
- migration job: `up` (the image entrypoint is `/app`).

## Ports

| Service | Variable | Target port |
|---|---|---|
| `nex-api` | Railway `PORT` | API listener |
| `nex-ws` | Railway `PORT` | WebSocket listener |
| `nex-worker` | none | none |

Railway target port must match the actual listener. Leave `NEX_HTTP_ADDR` and `NEX_WS_ADDR` empty on Railway so `PORT` is used. The backend binds to all interfaces through `:PORT`.

## API variables

Required:
- `NEX_ENV=production`
- `NEX_DATABASE_URL`
- `NEX_REDIS_URL`
- `NEX_APP_URL`
- `NEX_AUTH_ISSUER`
- `NEX_AUTH_AUDIENCE`
- `NEX_AUTH_KID`
- `NEX_AUTH_ACTIVE_KID`
- `NEX_AUTH_PRIVATE_KEY_PEM`
- `NEX_AUTH_ACCESS_TTL`
- `NEX_GOOGLE_CLIENT_ID`
- `NEX_SMTP_ADDR` or `NEX_BREVO_API_KEY`
- `NEX_SMTP_FROM`
- `NEX_CORS_ALLOWED_ORIGINS`
- `NEX_TRUSTED_PROXIES` (set to Railway proxy ranges or `*` only if required)
- Railway `PORT`

Optional or conditional:
- `NEX_LOG_LEVEL`
- `NEX_DB_MAX_CONNS`
- `NEX_DB_STATEMENT_TIMEOUT`
- `NEX_DB_LOCK_TIMEOUT`
- `NEX_RATE_LIMIT_ENABLED=true`
- `NEX_RATE_LIMIT_IP`
- `NEX_RATE_LIMIT_IP_WINDOW`
- `NEX_RATE_LIMIT_AUTH`
- `NEX_RATE_LIMIT_AUTH_WINDOW`
- `NEX_MEETING_BASE_URL`
- `NEX_S3_ENDPOINT`, `NEX_S3_REGION`, `NEX_S3_BUCKET`, `NEX_S3_ACCESS_KEY`, `NEX_S3_SECRET_KEY`, `NEX_S3_PRESIGN_TTL`
- `NEX_CLAMAV_ADDR` when media is enabled
- `NEX_UPLOAD_DAILY_LIMIT`
- `NEX_VAPID_PUBLIC_KEY`, `NEX_VAPID_PRIVATE_KEY`, `NEX_VAPID_SUBJECT`
- `NEX_AUTH_PRIVATE_KEY_FILE` (file-based alternative)
- `NEX_AUTH_PUBLIC_KEYS_FILE`
- `NEX_SMTP_USERNAME`, `NEX_SMTP_PASSWORD`
- `NEX_BREVO_API_KEY` (HTTPS alternative for hosts that block outbound SMTP)
- `NEX_HTTP_ADDR`, `NEX_WS_ADDR`, `NEX_OPS_ADDR` (overrides)

## Worker variables

Required:
- `NEX_ENV=production`
- `NEX_DATABASE_URL`
- `NEX_REDIS_URL` (used by realtime and job helpers where configured)
- `NEX_APP_URL`
- `NEX_AUTH_ISSUER`, `NEX_AUTH_AUDIENCE`, `NEX_AUTH_KID`, `NEX_AUTH_ACTIVE_KID`, and one of `NEX_AUTH_PRIVATE_KEY_PEM` or `NEX_AUTH_PRIVATE_KEY_FILE`
- `NEX_GOOGLE_CLIENT_ID` if Google sign-in is used
- `NEX_SMTP_ADDR` or `NEX_BREVO_API_KEY`, plus `NEX_SMTP_FROM`, for email delivery
- `NEX_RATE_LIMIT_ENABLED=true`

Conditional:
- S3 variables and `NEX_CLAMAV_ADDR` when media uploads are enabled
- `NEX_MEETING_BASE_URL`
- VAPID variables for Web Push

The worker exposes health and metrics on `NEX_OPS_ADDR` (default `:9090`). Do not create a public Railway domain for it.

## WS variables

Required:
- `NEX_ENV=production`
- `NEX_DATABASE_URL`
- `NEX_REDIS_URL`
- `NEX_CORS_ALLOWED_ORIGINS`
- Railway `PORT`

Optional or conditional:
- `NEX_LOG_LEVEL`
- `NEX_DB_MAX_CONNS`
- `NEX_DB_STATEMENT_TIMEOUT`
- `NEX_DB_LOCK_TIMEOUT`
- `NEX_WS_ADDR` (override)
- `NEX_OPS_ADDR`
- JWT verification keys if the gateway needs them (it primarily uses Redis and Postgres)

## Email delivery

Railway blocks outbound SMTP on Free, Trial, and Hobby plans. On those plans, set
`NEX_BREVO_API_KEY` and keep `NEX_SMTP_FROM`; the backend then sends through
Brevo's HTTPS API. On Pro plans or other hosts, `NEX_SMTP_ADDR` (and optional
`NEX_SMTP_USERNAME` / `NEX_SMTP_PASSWORD`) work as before.

## Migrations

Run migrations before enabling API and worker services:

1. Create a one-off Railway job using `BINARY=migrate`.
2. Command: `up`.
3. Check status with `status` if needed.

Do not run migrations on every API replica startup. Do not run destructive database commands.

## API documentation

Swagger UI is served at `/docs` on the public API and reads the embedded OpenAPI
contract from `/docs/openapi.yaml`. Both paths are public. The page loads the
UI assets from unpkg, so the browser needs internet access.

## Health checks

- Liveness: `GET /healthz` returns process health and does not check dependencies.
- Readiness: `GET /readyz` checks Postgres and Redis where configured.
- API and WS expose these on their public listener.
- Worker exposes them on `NEX_OPS_ADDR`.

## Security

- Keep PostgreSQL and Redis private.
- Store secrets in Railway variables.
- Do not put JWT private keys in build arguments or frontend variables.
- Rotate keys with `NEX_AUTH_ACTIVE_KID` and `NEX_AUTH_PUBLIC_KEYS_FILE`.
- Set `NEX_TRUSTED_PROXIES` for correct client IP handling.
- Keep ClamAV internal when media is enabled.
- Keep the worker internal only.
EOF
echo done