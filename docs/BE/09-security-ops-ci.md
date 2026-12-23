# 09 — Security, Operations and CI/CD

## 1. Configuration (environment variables)

Parsed into one typed `Config` at startup, validated, process exits on error. Secrets come from the secret manager, never from the repository.

| Variable | Required | Example or default | Notes |
| --- | --- | --- | --- |
| `APP_ENV` | yes | `local`, `staging`, `production` | Controls log format, debug endpoints |
| `LOG_LEVEL` | no | `info` | |
| `HTTP_ADDR` | api | `:8080` | |
| `WS_ADDR` | ws | `:8081` | |
| `INTERNAL_ADDR` | all | `:6060` | `pprof` and `/metrics`, never exposed publicly |
| `DATABASE_URL` | yes (secret) | `postgres://...` | Primary |
| `DATABASE_READ_URL` | no | | Replica when present |
| `DATABASE_MAX_CONNS` | no | `min(4 x vCPU, 25)` | Per instance and pool |
| `REDIS_URL` | yes (secret) | `redis://...` | |
| `S3_ENDPOINT`, `S3_REGION`, `S3_BUCKET`, `S3_ACCESS_KEY`, `S3_SECRET_KEY` | yes | MinIO locally | Secrets for keys |
| `USERCONTENT_BASE_URL` | yes | `https://usercontent.example` | Separate cookieless domain |
| `JWT_PRIVATE_KEY_PEM`, `JWT_KID`, `JWT_ISSUER`, `JWT_AUDIENCE` | yes | | EdDSA key, rotated every 90 days |
| `JWT_ACCESS_TTL`, `REFRESH_TTL` | no | `15m`, `30d` | |
| `GOOGLE_CLIENT_ID` | yes | | Verifies ID tokens |
| `CORS_ALLOWED_ORIGINS` | yes | `https://app.example` | Explicit list |
| `SMTP_URL` or `EMAIL_PROVIDER_*` | yes | Mailpit locally | |
| `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY`, `VAPID_SUBJECT` | yes | | Web push |
| `MEETING_PROVIDER`, `MEETING_PROVIDER_*` | yes | `fake` locally | Meeting link generation |
| `CLAMAV_ADDR` | yes | `clamav:3310` | Upload scanning |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | no | | Traces |
| `WORKER_QUEUE_DEFAULT`, `WORKER_QUEUE_CRITICAL`, `WORKER_QUEUE_BULK` | no | `20`, `10`, `4` | River workers per instance |
| `GOMEMLIMIT` | prod | 80 to 90% of container memory | |

## 2. Security checklist (mapped to the OWASP API Top 10)

| Risk | Controls in this design |
| --- | --- |
| Broken object-level authorization | Ownership checks in every use case through `Policy` functions. Authorization matrix test generated from OpenAPI. Ids are UUIDs, never trusted as proof of access |
| Broken authentication | Backend-owned identity, EdDSA JWT with short life, rotating refresh tokens with reuse detection, login rate limits, Google ID token validation |
| Broken object property authorization | Separate DTOs, explicit allowlists of updatable fields, no mass assignment from request bodies into domain objects |
| Unrestricted resource consumption | Rate limits per identity and route class, body size limits, pagination caps, upload quotas and size limits, bounded concurrency, request deadlines |
| Broken function-level authorization | Role required at the route, audited admin endpoints, MFA for administrators, two-person rule for `ops` flags |
| Unrestricted access to sensitive business flows | Idempotency, per-student invitation caps (later), booking and submission limits, cheating detection hooks |
| Server-side request forgery | Repository fetch uses a host allowlist, blocks private ranges, short timeouts and size caps |
| Security misconfiguration | Strict CORS allowlist, security headers, no debug endpoints publicly, minimal distroless images, least-privilege database roles, config validated at startup |
| Improper inventory management | OpenAPI is the inventory, breaking-change checks, deprecation policy |
| Unsafe consumption of APIs | Timeouts, circuit breakers, response size limits and schema validation for provider calls, webhook signature verification (later) |

Additional controls: SQL only through sqlc parameters, content type sniffing for uploads, ClamAV scan before use, user content on a separate cookieless domain, CSP in the Next.js app, `govulncheck` and dependency scanning in CI, secret scanning, signed images, append-only audit log, no personal data in logs, TLS 1.2 or higher with HSTS.

## 3. Roles and authorization summary

| Action | Student | Mentor | Reviewer | Admin | Anonymous |
| --- | --- | --- | --- | --- | --- |
| Read published catalog, public profile (if visible) | yes | yes | yes | yes | yes |
| Own profile, roadmaps, simulations, missions, submissions | yes | own | own | n/a | no |
| Book a mentor | yes | no (own sessions only) | no | no | no |
| Manage own availability and sessions | no | yes | no | no | no |
| Review assigned submissions | no | if also reviewer | yes | no | no |
| Create and join rooms | yes | yes | yes | yes | no |
| Approve mentors, publish content, moderate, flags | no | no | no | yes | no |

## 4. Personal data inventory

| Data | Module | Sensitivity | Retention |
| --- | --- | --- | --- |
| Email, display name, handle, locale, timezone | identity | Personal | Until account purge |
| University, faculty, year, goals, bio, links | identity | Personal | Until account purge |
| Mentor application proof | identity | Personal | Until decision plus a defined period (to confirm with counsel) |
| Refresh token hashes, user agent | identity | Security | Expiry plus 7 days |
| Progress, notes, simulation runs, fit reports | learning, sim | Personal | Until account purge |
| Submissions, process log, uploads, reviews | mission, verify | Personal, may include student work | Process log 12 months hot then archive, others until purge or as law requires |
| Evidence and confidence | evidence | Personal, trust record | Anonymise or delete on purge per legal decision |
| Bookings, notes, action items, feedback | mentoring | Personal | Until purge, with counterpart view rules |
| Room messages | rooms | Personal | 30 days |
| Notifications, sync log, devices | notify | Personal | 90 days, 30 days, until removal |
| Audit log | platform | Operational | At least 2 years (to confirm) |

Deletion and export are implemented as events handled by every module (`user.purge`, an export job). Legal review of the Egyptian personal-data protection law is a release-gate item.

## 5. Observability

**Logs:** JSON, fields `ts`, `level`, `msg`, `service`, `env`, `request_id`, `trace_id`, `user_id` (hashed), `route`, `status`, `duration_ms`. No personal data, tokens or bodies.

**Metrics (Prometheus):**

| Metric | Type | Use |
| --- | --- | --- |
| `http_server_requests_total`, `http_server_duration_seconds` | counter, histogram | RED per route |
| `db_pool_acquired_conns`, `db_pool_wait_seconds`, `db_query_duration_seconds` | gauge, histogram | Pool saturation, slow queries |
| `outbox_oldest_unpublished_seconds` | gauge | Alert over 120 |
| `river_queue_depth`, `river_job_duration_seconds`, `river_job_discarded_total` | gauge, histogram, counter | Queue health |
| `ws_connections`, `ws_messages_total`, `ws_dropped_slow_consumers_total` | gauge, counter | Realtime health |
| `booking_conflicts_total`, `room_full_total` | counter | Contention signals |
| `review_turnaround_seconds`, `review_unassigned_total` | histogram, counter | Product bottleneck |
| `cache_hits_total`, `cache_misses_total` | counter | Cache effectiveness |
| `ratelimit_rejected_total` | counter | Abuse and tuning |
| `partition_default_rows` | gauge | Alert when above 0 |
| `go_*`, `process_*` | standard | GC, goroutines, memory |

**Traces:** OpenTelemetry spans for HTTP handlers, DB queries, Redis calls, outbox relay, River jobs and outside calls, propagating `trace_id` through events (store it in the event envelope metadata).

**Alerts (symptoms and budgets):** SLO burn rate on availability and latency (fast and slow windows), outbox age, discarded jobs growing, DB pool wait high, replication lag (when replicas exist), partition rows in default, certificate expiry, backup failure, disk growth forecast, goroutine count growth on `ws`.

## 6. CI/CD

- **Trunk-based:** short-lived branches, PRs required, squash merge, Conventional Commits.
- **PR checks:** the stages in `08-testing-strategy.md` section 8.
- **Pipeline on main:** build one image per binary, scan, push, deploy to staging, smoke tests and k6 smoke, then promote to production with a canary (5 percent for 10 minutes, then ramp) and automatic rollback on SLO regression.
- **Migrations:** run as a separate job before the new code (expand). The contract step (dropping old columns) ships in a later release. Never edit an applied migration. Each migration is reviewed for locks (use `CREATE INDEX CONCURRENTLY` on large tables, add columns without volatile defaults).
- **Rollback:** redeploy the previous image (kept for 10 releases). Because migrations are expand-only, the previous version still works.
- **Environments:** local (compose), staging (production-like, anonymised seed data), production.
- **Starting resource sizes (assumptions):** `api` 2 vCPU and 1 GB, two replicas minimum. `ws` 2 vCPU and 2 GB, two replicas. `worker` 2 vCPU and 1 GB, two replicas. Postgres 4 vCPU, 16 GB, multi-AZ with synchronous standby. Redis 1 to 2 GB with a replica.

## 7. Runbooks (one file each under `docs/runbooks/`)

| Runbook | First steps |
| --- | --- |
| Primary database failure | Confirm failover, watch pool reconnects, verify write error rate returns to baseline, check replication to the new standby |
| Redis unavailable | Confirm fallbacks active (cache bypass, in-process limiter), watch DB load, restore Redis, warm caches |
| Outbox stuck | Check relay logs, long transactions blocking `SKIP LOCKED`, River queue depth, restart relay, verify oldest-event age falls |
| Discarded jobs growing | Identify consumer and error, fix, replay with the `replay` command, confirm idempotency |
| Leaked credential | Rotate the secret, revoke tokens if needed (`JWT` key rotation with overlap), audit access, notify as required |
| Accidental data deletion | Point-in-time restore into a side database, extract rows, reconcile, never restore over production blindly |
| Bad deploy | Roll back image, disable the feature flag, confirm SLO recovery, post-incident review |
| Partition missing | Run `platform.partitions.ensure` manually, move rows out of the default partition |
| WebSocket node overload | Check connection count and memory, scale out, drain a node with jittered reconnect |

Every runbook states symptoms, impact, the checks, the actions, and how to verify recovery.
