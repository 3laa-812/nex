# Backend System Design — Career Proof Network (Go + PostgreSQL)

Nov 29, 2026 · @3laa

## 1. Scope, Assumptions and Stack

This document designs the backend for the platform described in FRD v0.2: mentoring (academic and career), the Career Proof Network (simulations, gaps, missions, verification, evidence profile, opportunities), and Study Rooms. It is written for a small team, so every section says what to build first and what to defer until a measurable trigger fires.

**Guiding decisions**

| Decision | Choice | Why |
| --- | --- | --- |
| Language | Go | Cheap concurrency for WebSockets and workers, single static binaries, fast onboarding |
| System of record | PostgreSQL (managed, multi-AZ) | One database that also covers queue, search v1, and cache-like needs until scale demands more |
| Shape | Modular monolith, three binaries (`api`, `ws`, `worker`) from one repo | Microservices cost too much for a small team; module boundaries keep extraction possible |
| Async | Transactional outbox in Postgres, then a broker (NATS JetStream) once fanout grows | No lost events, and no broker to operate on day one |
| Realtime media | External meeting links first, then a self-hosted SFU (LiveKit is written in Go) | Video is the biggest cost driver, so we delay owning it |
| Search | Postgres FTS and `pg_trgm` first, Elasticsearch or OpenSearch later | Avoids a second datastore until Arabic relevance and filters need it |

**How the requested checklist maps to this platform**

Some items in the checklist come from other kinds of systems (inventory, chat). We keep every item, but anchor it to a real thing in this product.

| Checklist item | Where it applies here |
| --- | --- |
| Inventory logic | Mentor time slots, room seats, reviewer weekly capacity, mission team slots |
| Concurrency and race conditions | Double booking, joining a full room, assigning a reviewer, payment webhooks versus cancellation |
| Search at scale | Mentor, roadmap, mission and room discovery; later the employer candidate search by verified skills |
| Real-time communication | Study Rooms (presence, chat, goals, shared timer), notifications |
| Multi-device sync and offline delivery | PWA on phone and laptop: notifications, roadmap progress, mission process log |
| Fanout, media and CDN | Notification fanout, mission uploads, public Proof Profile pages |
| Event-driven and batch | Evidence pipeline (submission to confidence to gap report), streaks, digests |
| Sharding and cleanup jobs | Partitioned time-series tables, retention, expiring holds |
| Feature flags and rollouts | Gradual release of simulations, missions, employer features |

**Assumptions used for sizing** (change them and the math in section 4 changes with them)

- Egypt first, then Gulf; Arabic and English; mobile web is the main client.
- Phase targets: pilot (10K users), growth (500K), scale (5M registered, 1M daily active).
- Payments, employers and live video arrive after the MVP, but the design leaves room for them.

## 2. Architecture and Data Flows

Everything the product needs in the MVP runs as three Go binaries built from one repository, backed by one PostgreSQL cluster. Redis, a broker, object storage and a search index join as the triggers in section 9 are hit.

&#91;embedded content: system architecture · 3 binaries, 4 data stores, external services\]

The highlighted box is the only system of record. Redis and the broker can be wiped and rebuilt from it; losing Postgres is the only unrecoverable failure, which is why section 18 spends most of its effort there.

| Component | Responsibility | Scales by |
| --- | --- | --- |
| `api` | REST endpoints, authentication, authorization, request validation, domain logic, writing outbox events in the same transaction as state | Stateless replicas behind a load balancer |
| `ws` | WebSocket connections, subscriptions, presence, per-room fanout. Holds no business state | Replicas; Redis pub/sub joins the nodes |
| `worker` | Outbox relay, background jobs, event consumers, scheduled batch work | Replicas; jobs claimed with `FOR UPDATE SKIP LOCKED` |
| PostgreSQL | All business data, the outbox, the job queue (River), idempotency keys, v1 search | Vertical, read replicas, partitioning, then sharding by user |
| Redis | Cache, rate-limit counters, presence, pub/sub between `ws` nodes. Never the only copy of anything | Managed instance or cluster |
| Object storage | Mission uploads, avatars, exports | Managed, effectively unlimited |

**Flow A: book a mentor session**

1. The student picks a slot. `api` inserts a booking in state `held`. An exclusion constraint on the mentor's time range makes a double booking impossible (section 7).
2. Free session: the booking moves to `confirmed` immediately. Paid session: `api` creates a payment intent with an idempotency key and returns the hold expiry.
3. The payment gateway calls our webhook. `api` verifies the signature, then in one transaction marks the payment captured, confirms the booking and writes a `booking.confirmed` outbox row.
4. `worker` consumes the event: creates the meeting link, sends notifications to both sides, schedules reminders and builds the pre-session brief.
5. A periodic job releases holds whose payment never arrived.

**Flow B: mission submission to evidence**

1. The student uploads files directly to object storage with signed URLs, then submits. The submission becomes `submitted` and an outbox event `submission.created` is written.
2. An assignment job picks a reviewer with free weekly capacity, using `SKIP LOCKED` so two jobs never pick the same submission.
3. The reviewer scores against the rubric. In one transaction the system writes the review, appends an immutable `evidence_item` and writes `verification.completed`.
4. Consumers react independently: recompute skill confidence for the affected skills, refresh the gap report, update the streak, notify the student, invalidate the cached Proof Profile and update the search index.

**Flow C: join a Study Room**

1. `api` checks capacity and membership, then returns a short-lived WebSocket ticket.
2. The client connects to `ws`, which subscribes the connection to `room:{id}` and `user:{id}` channels.
3. Messages, goals, check-ins and timer events are written to Postgres for durable state, then published through Redis so every `ws` node delivers them.
4. Presence is a Redis key with a TTL refreshed by heartbeats.

**Flow D: notifications**

1. A domain event arrives from the outbox.
2. The notification module decides who is notified and through which channels, respecting preferences and quiet hours.
3. It writes an inbox row per recipient (the source of truth for multi-device sync), then pushes best-effort over WebSocket, Web Push or email.

**Flow E: employer search and invite (P2)**

1. The employer queries the candidate index with filters on verified skills, confidence and recency, only over students who opted in.
2. An invitation is stored in Postgres, subject to rate limits, and the student decides. Every profile view by an employer is logged for the student to see.

## 3. Non-Functional Targets

Targets are written so they can be measured and turned into alerts. Where a number is a first guess, it says so and gets revised after the pilot.

| Area | Target | Notes |
| --- | --- | --- |
| Availability, core API | 99.9% monthly (about 43 minutes of downtime) | Measured at the load balancer, excluding planned maintenance windows we announce |
| Availability, realtime (Rooms, push) | 99.5% monthly (about 3.6 hours) | Degrades gracefully: Rooms fall back to polling, notifications stay in the inbox |
| API latency | Reads p95 under 200 ms, writes p95 under 400 ms, p99 under 1 s | Server-side, excluding client network |
| Search latency | p95 under 300 ms | Postgres FTS first, same target after moving to a search engine |
| Realtime delivery | p99 under 500 ms inside one region | Room messages and timer events |
| Notification freshness | In-app inbox row under 5 s, push under 10 s at p95 | Inbox row is the source of truth; push is best effort |
| Durability, Postgres | RPO 5 minutes or less, RTO 30 minutes or less at MVP; RPO near zero and RTO 10 minutes later | Continuous WAL archiving, point-in-time recovery, a synchronous standby once money flows |
| Durability, files | Provider object-storage durability, versioning on for submissions | A submission cannot silently vanish |
| Evidence integrity | Verified evidence is append-only and every change is audited | Needed for employers to trust it |
| Consistency | Strong for money, bookings, capacity and evidence. Read-your-writes for a user's own data. Eventual (seconds) for search, confidence scores, gap reports, counters | Choice is per feature, listed in section 8 |
| Scalability | 10 times headroom at each phase without redesign | Stateless tiers scale horizontally, data tier by the ladder in section 9 |
| Security and privacy | Encryption in transit and at rest, least-privilege access, audit logs, deletion and export on request | Egyptian data-protection law (151 of 2020) to be reviewed by counsel |
| Recoverability | Restore drill every month, runbook for each critical dependency | A backup never tested is not a backup |
| Operability | Zero-downtime deploys and migrations, rollback in minutes | Expand and contract migrations (section 19) |

**Error budget policy:** when a service burns more than its monthly budget, feature rollouts for that area pause until reliability work restores it. This is the rule that keeps a small team from shipping itself into an outage.

## 4. Scale Estimation and Capacity Math

Every number below comes from an assumption stated here, so the estimate can be redone when real data arrives. Peak traffic is taken as 5 times the daily average, and a day as 86,400 seconds.

**Assumptions**

- Daily active users (DAU) are 20% of registered users in all three phases (pilot, growth, scale).
- A DAU makes 120 API calls per day (dashboard, roadmap, missions, notifications, sessions). 90% are reads.
- At peak, 10% of DAU hold a WebSocket connection, and 20% of those are inside a Room.
- 5% of DAU book a session per day, 20% submit a mission artifact per day, and 10% of submissions include an uploaded file averaging 2 MB.
- Each DAU receives 5 notifications per day, and half of all submissions become verified evidence items (100K per day at the scale phase).

| Metric | Pilot | Growth | Scale |
| --- | --- | --- | --- |
| Registered users | 10K | 500K | 5M |
| DAU | 2K | 100K | 1M |
| API calls per day | 240K | 12M | 120M |
| Average API QPS | 2.8 | 139 | 1,389 |
| Peak API QPS (5 times) | 14 | 694 | about 6,900 |
| Peak reads and writes at peak QPS | 13 and 1 | 625 and 70 | 6,250 and 690 |
| Peak concurrent WebSockets | 200 | 10K | 100K |
| Peak concurrent users in Rooms | 40 | 2K | 20K |
| Bookings per day | 100 | 5K | 50K |
| Mission submissions per day | 400 | 20K | 200K |
| File uploads per day | 40 | 2K | 20K (40 GB) |
| Notifications per day | 10K | 500K | 5M (58 per second average) |

**Storage at the scale phase, per year**

| Data | Row or object size | Volume | Size |
| --- | --- | --- | --- |
| Users and profiles | 2 KB | 5M | 10 GB |
| Roadmap topic progress | 100 B | 5M users times 40 topics | 20 GB |
| Bookings | 500 B | 50K per day | 9 GB |
| Evidence items | 2 KB | 100K per day | 73 GB |
| Mission process log | 200 B | 200K submissions times 50 entries per day | 730 GB |
| Notifications (90-day retention) | 300 B | 5M per day | 135 GB kept |
| Room chat (30-day retention) | 200 B | 2M per day | 12 GB kept |
| Outbox events (7-day retention) | 500 B | 10M per day | 35 GB kept |
| Mission uploads (object storage) | 2 MB | 20K per day | 14.6 TB per year |
| Product analytics events | 300 B | 30M per day | 9 GB per day, goes to a warehouse, not Postgres |

The Postgres heap adds up to about 1 TB in year one, and 1.5 to 2 TB with indexes. The mission process log is 70% of it, which is why it is partitioned by month and archived (section 17).

**Compute and network**

- **API replicas:** assuming a 2 vCPU replica sustains 500 QPS with database waits, peak 6,900 QPS needs 14 replicas, so run 16 for headroom.
- **Database concurrency:** with a 70% cache hit rate, 2,100 QPS reach Postgres. At 3 ms average query time, Little's law gives about 6 busy connections at any instant. A pooled limit of 100 to 200 connections through PgBouncer is ample. The primary is limited by write volume and storage, not by query rate.
- **WebSocket gateway:** at about 40 KB per connection, 100K connections need about 4 GB of memory. At 25K connections per node, run 4 nodes plus one spare. Message throughput is tiny (23 chat messages per second average, about 600 deliveries per second at peak), so the limit is connection count.
- **API bandwidth:** 120M calls times 15 KB average response is 1.8 TB per day, which is 167 Mbps on average and about 830 Mbps at peak, before the CDN removes static and public traffic.
- **Video, the real cost:** 5,000 concurrent video participants in rooms of 5, each receiving 4 streams at 0.3 Mbps, is 6 Gbps of egress from the SFU. This single line item dwarfs everything else, which is why video starts as external meeting links.
- **Search:** about 20K mentors, 10K roadmap topics and 5K missions are tiny. The candidate index for employers (5M profiles at roughly 5 KB) is about 25 GB, so the search cluster only becomes a real system in the employer phase.

**What the math says**

1. One well-provisioned Postgres primary with replicas carries the OLTP load through the scale phase, as long as large append-only tables are partitioned and archived.
2. The first things that need real scaling are WebSocket connection count and video egress, not database queries.
3. At scale phase, 200K submissions per day would need about 20,000 reviewers working 10 reviews a day. Human review capacity, not infrastructure, is the product bottleneck. This is why peer review, automated checks and rubric tooling matter, and 50K sessions per day also implies about 17K active mentors at 3 sessions each.

## 5. Storage and Schema Design

**Conventions**

- One Postgres database, one schema per module (`identity`, `catalog`, `learning`, `sim`, `mission`, `verify`, `evidence`, `mentoring`, `rooms`, `notify`, `payment`, `platform`). A module never joins another module's tables; it calls that module's Go interface or reads an event. This is what keeps later extraction possible.
- Primary keys are UUIDv7 (time-ordered, so inserts stay index-friendly and ids sort by creation). Generated in Go.
- All timestamps are `timestamptz` in UTC. Money is an integer in minor units (piasters) plus a currency code, never a float.
- State columns are `text` with `CHECK` constraints, not Postgres enums, because adding a value to an enum is awkward to migrate.
- `jsonb` is for payloads whose shape varies (rubric scores, simulation decisions), never for fields we filter or join on.
- Queries are written as SQL and compiled to typed Go with sqlc. Migrations run with goose or Atlas, forward-only, using expand and contract (section 19).
- Each aggregate that is edited concurrently carries a `version int` for optimistic locking.

**Core tables (abridged, the parts that carry design decisions)**

```sql
CREATE EXTENSION IF NOT EXISTS btree_gist;
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE identity.users (
  id         uuid PRIMARY KEY,
  email      citext UNIQUE NOT NULL,
  locale     text NOT NULL DEFAULT 'ar',
  status     text NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended','deleted')),
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE identity.user_roles (
  user_id uuid NOT NULL REFERENCES identity.users(id),
  role    text NOT NULL CHECK (role IN ('student','mentor','reviewer','employer','org_admin','admin')),
  PRIMARY KEY (user_id, role)
);

CREATE TABLE learning.student_topic_progress (
  student_id uuid NOT NULL,
  topic_id   uuid NOT NULL,
  status     text NOT NULL CHECK (status IN ('todo','doing','done')),
  notes      text,
  version    int  NOT NULL DEFAULT 1,
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (student_id, topic_id)
);

CREATE TABLE mission.submissions (
  id           uuid PRIMARY KEY,
  mission_id   uuid NOT NULL,
  team_id      uuid,
  submitted_by uuid NOT NULL,
  state        text NOT NULL CHECK (state IN ('draft','submitted','in_review','verified','needs_revision')),
  artifact_keys text[] NOT NULL DEFAULT '{}',
  version      int NOT NULL DEFAULT 1,
  created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE mission.process_log (
  id            uuid NOT NULL,
  submission_id uuid NOT NULL,
  author_id     uuid NOT NULL,
  kind          text NOT NULL,
  body          jsonb NOT NULL,
  created_at    timestamptz NOT NULL,
  PRIMARY KEY (created_at, id)
) PARTITION BY RANGE (created_at);

CREATE TABLE verify.reviews (
  id            uuid PRIMARY KEY,
  submission_id uuid NOT NULL,
  reviewer_id   uuid NOT NULL,
  rubric_id     uuid NOT NULL,
  scores        jsonb NOT NULL,
  feedback      text,
  created_at    timestamptz NOT NULL DEFAULT now(),
  UNIQUE (submission_id, reviewer_id)
);

CREATE TABLE evidence.evidence_items (
  id            uuid PRIMARY KEY,
  student_id    uuid NOT NULL,
  skill_id      uuid NOT NULL,
  kind          text NOT NULL,
  review_id     uuid NOT NULL,
  level         smallint NOT NULL,
  occurred_at   timestamptz NOT NULL,
  content_hash  bytea NOT NULL,
  supersedes_id uuid REFERENCES evidence.evidence_items(id)
);

CREATE TABLE evidence.skill_confidence (   -- a projection, rebuildable from evidence_items
  student_id  uuid NOT NULL,
  skill_id    uuid NOT NULL,
  level       text NOT NULL CHECK (level IN ('high','medium','low')),
  reasons     jsonb NOT NULL,
  computed_at timestamptz NOT NULL,
  PRIMARY KEY (student_id, skill_id)
);

CREATE TABLE mentoring.bookings (
  id              uuid PRIMARY KEY,
  mentor_id       uuid NOT NULL,
  student_id      uuid NOT NULL,
  during          tstzrange NOT NULL,
  state           text NOT NULL CHECK (state IN ('held','confirmed','completed','cancelled','no_show','expired')),
  hold_expires_at timestamptz,
  price_minor     bigint NOT NULL DEFAULT 0,
  currency        char(3) NOT NULL DEFAULT 'EGP',
  EXCLUDE USING gist (mentor_id  WITH =, during WITH &&) WHERE (state IN ('held','confirmed')),
  EXCLUDE USING gist (student_id WITH =, during WITH &&) WHERE (state IN ('held','confirmed'))
);

CREATE TABLE rooms.rooms (
  id           uuid PRIMARY KEY,
  owner_id     uuid NOT NULL,
  kind         text NOT NULL CHECK (kind IN ('focus','study','mission','mock_interview')),
  capacity     int  NOT NULL CHECK (capacity BETWEEN 2 AND 50),
  member_count int  NOT NULL DEFAULT 0 CHECK (member_count <= capacity)
);
```

**Evidence is append-only.** A trigger rejects every update and delete, and the application role has no `UPDATE` or `DELETE` privilege on the table. A correction is a new row whose `supersedes_id` points at the old one, so history is never rewritten and the Proof Profile can always explain itself.

```sql
CREATE FUNCTION evidence.deny_mutation() RETURNS trigger AS $$
BEGIN RAISE EXCEPTION 'evidence_items is append-only'; END $$ LANGUAGE plpgsql;
CREATE TRIGGER evidence_append_only BEFORE UPDATE OR DELETE ON evidence.evidence_items
  FOR EACH ROW EXECUTE FUNCTION evidence.deny_mutation();
```

`skill_confidence` is a projection. It can be deleted and rebuilt from `evidence_items`, so changing the confidence rules never needs a data migration, only a replay.

**Indexes that matter** (every index costs writes, so each one is tied to a query)

| Table | Index | Serves |
| --- | --- | --- |
| `bookings` | the two GiST exclusion constraints | Double-booking prevention and overlap lookups for a mentor or student |
| `bookings` | `(student_id, state, lower(during))` | Student's upcoming sessions |
| `student_topic_progress` | primary key `(student_id, topic_id)` | Roadmap screen for one student |
| `submissions` | `(mission_id, state)` and `(submitted_by, created_at DESC)` | Reviewer queue and student history |
| `evidence_items` | `(student_id, skill_id, occurred_at DESC)` | Proof Profile and confidence recompute |
| `process_log` | `(submission_id, created_at)` within each partition | Reviewer reads a submission's process |
| `notifications` | `(user_id, seq DESC)` per partition | Inbox and sync |
| search columns | GIN on `tsvector` and on `gin_trgm_ops` | Search v1 (section 10) |

**Partitioned tables** (by month, via `pg_partman` or a small scheduled job): `mission.process_log`, `notify.notifications`, `rooms.messages`, `platform.audit_log`, `platform.outbox`. Retention for each is in section 17.

## 6. API Design and Idempotency

**Conventions**

| Topic | Rule |
| --- | --- |
| Style | REST over HTTPS and JSON, resource-oriented, versioned in the path (`/v1`). OpenAPI 3.1 is the contract: server stubs are generated with oapi-codegen and the Next.js client is generated from the same file, so the frontend gets typed calls for free |
| Authentication | The backend owns identity. Login (Google or email) yields a 15-minute access token (signed JWT, keys published as JWKS and rotated) and a rotating refresh token with reuse detection. NextAuth in the Next.js app only handles the sign-in flow and stores the backend tokens |
| Authorization | Role check at the route, then an ownership or policy check in the domain layer (can this user touch this booking, this submission). Policies are plain Go functions with table tests |
| Pagination | Keyset (cursor) pagination: `?limit=50&cursor=...`, response carries `next_cursor`. No `OFFSET` on any table that can grow |
| Errors | `application/problem+json` (RFC 9457) with a stable machine `code`, a human `detail`, and the `request_id` |
| Concurrency control | Editable resources return an `ETag` built from `version`. Updates send `If-Match`, and a stale write gets `412` |
| Idempotency | Header `Idempotency-Key` on every non-idempotent POST that creates money, bookings, submissions or invitations (below) |
| Rate limiting | Headers `RateLimit-Limit`, `RateLimit-Remaining`, `Retry-After` on `429` (section 16) |
| Caching | Public endpoints only (`GET /v1/profiles/{handle}`, catalog) send `Cache-Control` and `ETag`. Everything private is `no-store` |
| Bulk | Where a screen needs many things (dashboard), one aggregate endpoint beats ten calls. `GET /v1/me/dashboard` is composed server-side from module interfaces |

**Endpoint map** (abridged; each row is a module)

| Module | Main endpoints | Notes |
| --- | --- | --- |
| Auth | `POST /v1/auth/exchange`, `POST /v1/auth/refresh`, `POST /v1/auth/logout`, `GET /v1/me` | Exchange takes the provider's proof and returns our tokens |
| Catalog | `GET /v1/tracks`, `GET /v1/roadmaps/{id}`, `GET /v1/skills` | Highly cacheable, versioned content |
| Learning | `GET /v1/me/roadmaps`, `PUT /v1/me/roadmaps/{id}/topics/{topicId}`, `POST /v1/roadmap-advisor/recommendations` | Topic update uses `If-Match` |
| Simulations | `GET /v1/simulations`, `POST /v1/simulations/{id}/runs`, `POST /v1/simulation-runs/{id}/steps`, `POST /v1/simulation-runs/{id}/reflection`, `GET /v1/me/career-fit` | Steps are idempotent by client-generated step id |
| Gaps | `GET /v1/me/gap-report?role={id}` | Reads a precomputed projection |
| Missions | `GET /v1/missions`, `POST /v1/missions/{id}/enrollments`, `POST /v1/uploads/presign`, `POST /v1/submissions`, `POST /v1/submissions/{id}/process-log` | Uploads go straight to object storage |
| Verification | `GET /v1/reviewer/queue`, `POST /v1/submissions/{id}/reviews`, `POST /v1/submissions/{id}/appeals` | Reviews are immutable once submitted |
| Evidence | `GET /v1/me/evidence`, `GET /v1/profiles/{handle}`, `PATCH /v1/me/profile-visibility` | Public profile is cached at the CDN |
| Mentoring | `GET /v1/mentors`, `GET /v1/mentors/{id}/availability`, `POST /v1/bookings`, `POST /v1/bookings/{id}/cancel`, `PUT /v1/bookings/{id}/notes` | `POST /v1/bookings` requires an idempotency key |
| Rooms | `GET /v1/rooms`, `POST /v1/rooms`, `POST /v1/rooms/{id}/join`, `GET /v1/rooms/{id}/messages?cursor=` | `join` returns the WebSocket ticket |
| Notifications and sync | `GET /v1/notifications`, `POST /v1/notifications/read`, `GET /v1/sync?since={cursor}` | See section 13 |
| Payments | `POST /v1/payments/intents`, `POST /webhooks/payments/{provider}` | Webhook is signed and deduplicated |
| Employer (P2) | `POST /v1/employer/candidate-search`, `POST /v1/invitations`, `GET /v1/me/profile-views` | Opt-in candidates only, heavily rate limited |
| Admin | `/v1/admin/...` (mentor approvals, content, reports, flags) | Separate role, every action audited |

**Idempotency design**

A client that loses its connection after sending `POST /v1/bookings` must be able to retry without booking twice. The server stores the outcome of the first attempt under the client's key and replays it.

```sql
CREATE TABLE platform.idempotency_keys (
  user_id         uuid NOT NULL,
  key             text NOT NULL,
  route           text NOT NULL,
  request_hash    bytea NOT NULL,
  state           text NOT NULL CHECK (state IN ('in_progress','completed')),
  response_status int,
  response_body   jsonb,
  locked_until    timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, key)
);
```

1. Middleware starts a transaction and runs `INSERT ... ON CONFLICT DO NOTHING` with `state = in_progress` and a short `locked_until`. If a row was inserted, the request is the first attempt, so it proceeds.
2. If the row already exists, compare `request_hash`. A different hash on the same key is a client bug and returns `422 idempotency_key_reuse`.
3. `completed`: return the stored status and body with the header `Idempotent-Replayed: true`. Nothing runs again.
4. `in_progress` and not yet expired: return `409` with `Retry-After`, because the first attempt is still running. If the lock expired, the previous attempt crashed, so take over.
5. The handler writes its business rows and the final response into the same transaction, so "effect happened" and "key completed" commit together or not at all.
6. When the handler must call an outside system (the payment gateway), commit an intent row first, call the gateway using our key as the gateway's idempotency key, then finalize in a second transaction. A reconciliation job repairs any intent left half-finished.

Keys live for 48 hours, then a cleanup job removes them (section 17). Other idempotency sources: payment webhooks are deduplicated by a unique `(provider, event_id)` row, and offline client mutations carry a client-generated UUID that is their own key.

**WebSocket protocol**

The client gets a single-use ticket from `POST /v1/rooms/{id}/join` or `POST /v1/ws/ticket`, then opens `wss://ws.<domain>/v1?ticket=...`. Messages are JSON envelopes.

| Direction | Type | Meaning |
| --- | --- | --- |
| client to server | `sub` and `unsub` | Subscribe to `room:{id}` or `user:{id}`, with an optional `last_seq` to resume |
| client to server | `msg` | Chat message, goal or check-in, carrying a client-generated id so a retry is harmless |
| client to server | `ack` | Confirms delivery up to a sequence number |
| server to client | `event` | `{t, id, seq, room, d}`. `seq` is monotonic per channel, so clients detect gaps |
| server to client | `resync` | Tells the client it missed too much and must reload state over REST |
| both | `ping` and `pong` | Heartbeat every 25 seconds. Missing two closes the connection |

## 7. Data Modeling and Inventory Logic

The platform sells scarce things: a mentor's hour, a seat in a room, a reviewer's weekly capacity. Each is an inventory with a rule that must never be broken, so each gets a constraint in the database, not only a check in Go.

| Inventory | Unit | Invariant | Enforced by |
| --- | --- | --- | --- |
| Mentor time | Time range | A mentor is never in two confirmed or held sessions at once | GiST exclusion constraint on `during` |
| Student time | Time range | A student is never in two sessions at once | Second exclusion constraint |
| Room seats | Seat | Members never exceed capacity | Guarded counter update plus `CHECK` |
| Mission team slots | Seat | Team size never exceeds the mission limit | Same guarded counter |
| Reviewer capacity | Reviews per week | A reviewer is never assigned past their weekly cap | Guarded counter row per reviewer and week |
| Student quota (for example free sessions on a plan) | Count per period | Usage never exceeds the quota | Guarded counter row |
| Mentor weekly limit | Sessions per week | A mentor's own cap is respected | Row lock on the mentor, then count |

**Mentor availability is derived, not stored as slots**

Storing every future slot as a row means keeping millions of rows in sync with every rule change. Instead the schema keeps what the mentor actually said, and free slots are computed.

```sql
CREATE TABLE mentoring.availability_rules (
  id           uuid PRIMARY KEY,
  mentor_id    uuid NOT NULL,
  weekday      smallint NOT NULL CHECK (weekday BETWEEN 0 AND 6),
  start_time   time NOT NULL,
  end_time     time NOT NULL,
  tz           text NOT NULL,
  slot_minutes int  NOT NULL DEFAULT 45
);

CREATE TABLE mentoring.time_off (
  mentor_id uuid NOT NULL,
  during    tstzrange NOT NULL
);
```

The availability endpoint loads the rules, time off and existing bookings for the next 60 days, and subtracts in Go using the mentor's time zone (so daylight-saving changes are handled by the standard library, not by us). The result is cached for 30 seconds per mentor and invalidated on any booking or rule change. This view can be slightly stale. The write path is what guarantees correctness.

**Reserving a slot**

Ranges are half-open, `[start, end)`, so back-to-back sessions do not collide.

```sql
BEGIN;
-- free any expired holds in this window first, so a dead hold never blocks a real booking
UPDATE mentoring.bookings SET state = 'expired'
 WHERE mentor_id = $1 AND state = 'held' AND hold_expires_at < now() AND during && $2;

INSERT INTO mentoring.bookings (id, mentor_id, student_id, during, state, hold_expires_at, price_minor)
VALUES ($3, $1, $4, $2, 'held', now() + interval '10 minutes', $5);
-- SQLSTATE 23P01 (exclusion_violation) => respond 409 slot_taken
COMMIT;
```

Free sessions skip the hold and go straight to `confirmed`. Paid sessions stay `held` until the payment webhook confirms them or the expiry job marks them `expired`. A payment that arrives for an already expired hold is either re-confirmed (if the slot is still free) or refunded automatically.

**Room seats**

Insert the membership first, then claim the seat, in one transaction. If the guarded update matches no row, the room is full, and the transaction rolls back including the membership row.

```sql
INSERT INTO rooms.members (room_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;  -- 0 rows = already a member
UPDATE rooms.rooms SET member_count = member_count + 1
 WHERE id = $1 AND member_count < capacity;                                           -- 0 rows = full
```

Leaving decrements the counter the same way. A nightly job compares `member_count` with the real member rows and repairs drift, because a counter is a cache of a count and caches drift.

**Reviewer capacity and assignment**

```sql
CREATE TABLE verify.reviewer_capacity (
  reviewer_id uuid NOT NULL,
  week_start  date NOT NULL,
  max_reviews int  NOT NULL,
  assigned    int  NOT NULL DEFAULT 0 CHECK (assigned <= max_reviews),
  PRIMARY KEY (reviewer_id, week_start)
);
```

The assignment job picks candidates by skill match, drops anyone with a conflict of interest, orders by lowest load, and claims capacity with `UPDATE ... SET assigned = assigned + 1 WHERE assigned < max_reviews RETURNING`. If the update returns no row, it tries the next candidate.

**Data modeling notes that follow from the product**

- A student's progress, evidence and confidence are keyed by `student_id` first, so they sit together and shard together later (section 9).
- Mentors, skills, roadmaps and rubrics are shared reference data. They stay in one place and are cached or replicated, never sharded.
- Evidence is immutable and everything derived from it (confidence, gap report, profile) is a rebuildable projection.

## 8. Concurrency and Race Conditions

The default rule: let the database arbitrate. A constraint or a guarded `UPDATE` cannot be bypassed by two requests landing at the same millisecond, while an `if` in Go can.

| Scenario | What can go wrong | Mechanism | On conflict |
| --- | --- | --- | --- |
| Two students book the same slot | Double booking | Exclusion constraint on the mentor's time range | `409 slot_taken` |
| Student double-clicks pay or retries after a timeout | Two charges or two bookings | Idempotency key, plus a unique payment per booking | Replay the first result |
| Payment webhook races with cancellation or hold expiry | Confirmed booking that was cancelled, or money taken for a dead hold | Guarded transitions `UPDATE ... WHERE state = 'held'`, check rows affected, refund path for late payments | Automatic refund or re-confirm |
| Last seat in a room | Overbooked room | Guarded counter update, `CHECK` as last defence | `409 room_full` |
| Two jobs pick the same submission or reviewer | Duplicate or over-assigned review | `FOR UPDATE SKIP LOCKED` claim, `UNIQUE (submission_id, reviewer_id)`, capacity counter | The loser takes the next row |
| Two reviewers finalize one submission | Conflicting verdicts | Lock the submission row, check state and quorum rule inside the transaction | Second reviewer sees it closed |
| Same student edits progress on phone and laptop | Lost update | `version` column with `If-Match`. Status merges by latest change, notes are append-only entries | `412`, client merges and retries |
| Several events on the same day | Streak counted twice | `INSERT INTO activity_days ... ON CONFLICT DO NOTHING`, streak derived from the days | No-op |
| Confidence recompute racing with new evidence | Stale confidence overwrites a newer one | Recompute is a pure function of the evidence set, serialized per `(student, skill)` with `pg_advisory_xact_lock`, and writes only if `computed_at` is newer | Skip or recompute again |
| Several relay workers read the outbox | Event published twice or skipped | Batches claimed with `FOR UPDATE SKIP LOCKED`, at-least-once delivery, idempotent consumers | Duplicate is harmless |
| Rate-limit counters across API nodes | Limit exceeded under load | Atomic Lua script in Redis | `429` |
| Account deletion while jobs are in flight | Jobs recreate deleted data | Tombstone checked at the start of every job and consumer | Job exits |

**State machines.** Every entity with a lifecycle has an allowed-transition table in code, and each transition is one guarded statement.

| Entity | Transitions |
| --- | --- |
| Booking | `held` to `confirmed`, `expired` or `cancelled`; `confirmed` to `completed`, `cancelled` or `no_show` |
| Payment | `created` to `authorized` to `captured` to `refunded`; any state to `failed` |
| Submission | `draft` to `submitted` to `in_review` to `verified` or `needs_revision`; `needs_revision` back to `submitted` |
| Invitation (P2) | `sent` to `accepted`, `declined` or `expired` |

```sql
UPDATE mentoring.bookings SET state = 'confirmed'
 WHERE id = $1 AND state = 'held' AND hold_expires_at > now();
-- rows affected = 0 means someone else already moved it; read the current state and decide
```

**Transaction rules**

- Default isolation is `READ COMMITTED`. The few multi-row invariants that need more are covered by constraints, locks or guarded updates, so `SERIALIZABLE` is not needed in the MVP.
- Transactions are short, and never contain a network call to another system.
- When a flow touches several tables, lock in a fixed order (booking, then payment, then ledger) so two flows cannot deadlock each other.
- Settings: `lock_timeout` 2 s and `statement_timeout` 5 s for API connections, longer for workers.
- A single helper wraps every transaction and retries on serialization failure (`40001`) and deadlock (`40P01`).

```go
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(pgx.Tx) error) error {
	for attempt := 0; attempt < 3; attempt++ {
		err := pgx.BeginFunc(ctx, pool, fn)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && (pgErr.Code == "40001" || pgErr.Code == "40P01") {
			time.Sleep(backoffWithJitter(attempt))
			continue
		}
		return err
	}
	return ErrTooManyRetries
}
```

**Money.** Payouts and refunds use a double-entry `ledger_entries` table (every movement is two rows that sum to zero, never updated). Balances are derived by summing, and the reconciliation job compares our ledger with the gateway's settlement report every day.

## 9. Caching, Sharding and Scaling to Millions

The order matters: cache, then replicate reads, then partition, then split by function, and only then shard. Each step is cheaper and less risky than the next, and the capacity math in section 4 says the first four are enough through the scale phase.

**Caching layers**

| What | Where | TTL | Invalidation |
| --- | --- | --- | --- |
| Roadmaps, skills, rubrics (catalog) | In-process and Redis | 5 min, key includes the content version | Version bump on publish makes old keys unreachable |
| Mentor cards and list results | Redis | 60 s | `mentor.updated` event |
| Mentor availability | Redis | 30 s | Booking or rule change event |
| Public Proof Profile | CDN and Redis | 60 s, then serve stale for up to 5 min while refreshing | `evidence.added` event purges the CDN path |
| Dashboard aggregate | Redis, per user | 15 s | The user's own writes delete the key |
| Session and permissions | Redis | 5 min | Role change event |

**Rules for every cache**

- Cache-aside: read the cache, on a miss read Postgres and fill. The database stays the truth.
- Stampede protection: concurrent misses for one key collapse into one load with `singleflight`. TTLs get random jitter so keys do not expire together.
- Never cache a decision that moves money or consumes capacity (slot availability at booking time, seat counts at join time). Those always hit the database.
- Cache failure is not an outage: on a Redis error the request goes to Postgres, protected by a per-route limiter so a cold cache cannot flatten the database.
- Read-your-writes: after a write, the response sets a short cookie that pins that user's reads to the primary for 5 seconds, so replica lag is never visible to the person who just made the change.

**Database scaling ladder**

| Step | Trigger to move | Action |
| --- | --- | --- |
| 0. Managed Postgres, multi-AZ, PgBouncer in transaction mode | Day one | Index discipline, `pg_stat_statements` reviewed weekly, slow-query budget |
| 1. Read replicas | Primary CPU above 60% sustained, or heavy read screens (dashboard, search) slowing writes | Route read-only queries to replicas, lag alert at 1 s, automatic fallback to primary when lag is high |
| 2. Partition large append-only tables | A table above about 50 GB, or retention deletes becoming slow | Monthly partitions, drop old partitions instead of deleting rows |
| 3. Functional split | Notifications, outbox, chat or audit write volume hurts core latency | Move those schemas to a second Postgres cluster. Because modules never join across schemas, this is a connection-string change |
| 4. Scale the machine | CPU or IOPS ceiling | Larger instance and provisioned IOPS. Often cheaper than the engineering cost of sharding |
| 5. Shard by student | Write throughput or dataset size exceeds what step 4 can hold, with measured evidence | Logical shards (see below) |

PgBouncer in transaction mode means no session-level state. That is why the design uses transaction-scoped advisory locks (`pg_advisory_xact_lock`) and never session locks.

**Sharding plan (designed now, built only if step 5 is reached)**

- **Shard key:** `student_id`. Progress, submissions, evidence, confidence, notifications and the student side of bookings all live together, so the Proof Profile and dashboard are single-shard queries.
- **Virtual shards:** hash the key into 1,024 virtual shards, then map virtual shards to physical clusters. Adding a cluster moves some virtual shards, so no rehash of the world. Citus is an alternative that does this inside Postgres.
- **Reference data** (mentors, skills, roadmaps, rubrics) is small and read-mostly. It is replicated to every shard or served from a shared cluster, never sharded.
- **Queries that cross shards** are served by read models, not by scatter-gather:

| Query | Served by |
| --- | --- |
| Mentor views their students' progress | A mentor-side read model updated from events |
| Reviewer queue | A small global queue table, not sharded |
| Employer candidate search | The search index (section 10) |
| Admin analytics and Career Intelligence | The analytics warehouse |

- **Resharding:** move a virtual shard with logical replication, dual-write briefly, then cut over and verify by checksum.

**Stateless tiers.** `api` autoscales on CPU and requests in flight, `ws` on connection count, `worker` on queue depth. All three are replaceable at any moment, which is what makes rolling deploys and spot capacity safe.

## 10. Search at Scale

What we search, and when each index is needed:

| Index | Documents | Typical query | Phase |
| --- | --- | --- | --- |
| Mentors | About 20K | Track, topic, language, price, rating, next available | MVP |
| Roadmaps and topics | About 10K | Free text in Arabic or English | MVP |
| Missions and simulations | About 5K | Skill, difficulty, type | MVP |
| Rooms | Active and upcoming | Subject, time, language | MVP |
| Candidates | Up to millions | Verified skills, confidence, recency, university | P2 (employers) |

**Search v1: PostgreSQL, no extra system**

Postgres has no Arabic text-search dictionary, so normalization happens in Go and is applied the same way when indexing and when querying: strip diacritics and tatweel, unify alef forms, unify ya and alef maqsura, lowercase Latin text. Text search then uses the `simple` configuration, and `pg_trgm` adds typo tolerance and prefix matching.

```sql
ALTER TABLE mentoring.mentor_profiles ADD COLUMN search tsvector GENERATED ALWAYS AS (
  to_tsvector('simple', coalesce(name_norm,'') || ' ' || coalesce(headline_norm,'') || ' ' || coalesce(topics_norm,''))
) STORED;
CREATE INDEX ON mentoring.mentor_profiles USING gin (search);
CREATE INDEX ON mentoring.mentor_profiles USING gin (name_norm gin_trgm_ops);
```

Filters (track, language, price) use ordinary B-tree indexes and combine with the text match. This is enough while an index has tens of thousands of documents.

**When to add Elasticsearch or OpenSearch**

Move when at least one of these is true: relevance complaints that need Arabic stemming or synonyms (for example Arabic and English spellings of the same skill), faceted filtering that is slow in Postgres, or the employer candidate search over millions of profiles with nested skill filters.

- **Analyzers:** the built-in `arabic` analyzer for Arabic fields and `english` for English, as multi-fields. `edge_ngram` for autocomplete. A synonym list maintained by the content team.
- **Candidate document:** `student_id`, track, university, an opt-in flag, availability for trials, and a nested `skills` array of `{skill_id, confidence, evidence_count, last_evidence_at}`. Nested queries let an employer ask for "high confidence in API design with evidence in the last 12 months".
- **Shards:** mentors, roadmaps, missions and rooms each fit in one primary shard. The candidate index is about 25 GB, so three primary shards with one replica, keeping shards in the 10 to 30 GB range.
- **Ranking:** BM25 combined with a function score on rating, how soon the mentor is available, language match and verification level. Click-through data tunes the weights later.

**Indexing pipeline**

1. A domain change writes an outbox event in the same transaction as the data.
2. The indexer consumer reads the entity from Postgres (not from the event payload, which could be stale), builds the denormalized document and bulk-indexes it.
3. The entity `version` is used as the external document version, so an old event can never overwrite a newer document.
4. Deletes and opt-outs are tombstone events, applied within minutes.
5. Index names are versioned (`mentors_v3`) behind an alias. A reindex builds the new index in the background and flips the alias, with no downtime.
6. A nightly job compares document counts and a sample of hashes between Postgres and the index, and repairs drift.

**Correctness rules**

- The index is a convenience copy. Access control is never decided from it: results are re-checked against Postgres for visibility (opt-in, suspended accounts) before they are returned.
- Employer queries are rate limited, logged, and return confidence levels, not raw internals.
- If the search cluster is down, mentors, roadmaps and missions fall back to Postgres search, and candidate search shows a clear temporary-unavailable message.

## 11. Replication and Global Routing

Users are in Egypt first, then the Gulf. The product has no need for multi-primary writes, so the design stays single-primary and spends its effort on read locality, durability and recovery.

**Topology by phase**

| Phase | Topology | Durability |
| --- | --- | --- |
| Pilot and growth | One region, three availability zones. Postgres primary with a synchronous standby in a second zone. Backups and WAL archived to object storage, with a copy in another region | Zone failure: automatic failover, near-zero data loss. Region loss: restore from the other-region copy, RPO about 5 minutes |
| Scale | Add one or two asynchronous read replicas in the same region for read routing | Same, plus read capacity |
| Disaster recovery | A warm standby in a second region (asynchronous physical replica) | Region loss: promote the standby, RPO seconds, RTO 15 to 30 minutes by runbook |
| Only if Gulf latency or residency demands it | Read replicas and read-only API nodes in a Gulf region. Writes are forwarded to the primary region | Reads local, writes pay the cross-region trip |

Multi-primary or active-active is deliberately not planned: it adds conflict resolution to every feature, and nothing in the product (bookings, evidence, money) tolerates last-write-wins.

**Choosing the region.** Measure round-trip time from Cairo, Riyadh and Dubai to the candidate regions (a European region and a Middle East region) before deciding, and check data-residency obligations with counsel, because the Egyptian personal-data law restricts moving personal data across borders in some cases.

**Routing**

- A CDN with anycast fronts static assets and public Proof Profile pages. This is the only global component in the early phases.
- The API and WebSocket endpoints sit in the primary region. When a second serving region exists, latency-based DNS sends users to the nearest one, and WebSocket connections stay on the node they connected to.
- **Reads from replicas:** a write returns a token carrying the primary's WAL position. A later read goes to a replica only if the replica has replayed past that position, otherwise it goes to the primary. The simple version, pinning to the primary for 5 seconds after a write, ships first.
- **Writes in a remote region:** forwarded to the primary region's API, with a retry that is safe because of idempotency keys.

**Every store, how it is replicated, and what a loss costs**

| Store | Replication | If it is lost |
| --- | --- | --- |
| PostgreSQL | Synchronous standby, async replicas, WAL archive, cross-region copy | The only unrecoverable loss, hence the investment |
| Redis | Replica per zone | Rebuilt from Postgres. Presence and rate-limit state reset, which is acceptable |
| NATS JetStream | Three nodes across zones, streams with 3 replicas | Events replayed from the outbox, which is still in Postgres |
| Object storage | Versioning on, optional cross-region replication for submissions | Evidence artifacts protected against deletion and region loss |
| Search index | Replica shards | Rebuilt from Postgres by the reindex job |

**Failover behaviour.** In-region failover on a managed service takes minutes. Services retry connections with backoff and reconnect their pools, and idempotency keys make retried requests safe. Cross-region promotion is a human decision made from a runbook, rehearsed twice a year.

## 12. Real-Time Communication Architecture

Realtime serves two things: Study Rooms (presence, chat, goals and check-ins, a shared timer) and live notifications. Audio and video are a separate concern, handled last.

**Gateway design (`ws` binary)**

| Concern | Decision |
| --- | --- |
| Transport | WebSocket (the `coder/websocket` library). The same event bus can serve Server-Sent Events as a fallback for hostile networks |
| Authentication | A single-use ticket from the API, stored in Redis for 60 seconds and bound to user and room. The socket never carries the long-lived token in the URL |
| Per-connection model | One reader goroutine, one writer goroutine, and a bounded outbound channel (256 messages). A client too slow to drain it is disconnected and told to resync, so one slow phone cannot hold memory for everyone |
| Limits | 4 KB per message, 10 messages per second per connection, at most 5 connections per user (several devices), at most 50 members per room |
| Heartbeat | Ping every 25 seconds. Two missed pongs close the connection. Load balancer idle timeout is set above that |
| Authorization | Membership is re-checked on every `sub`, and cached for a short time on the node |
| Origin and abuse | Origin check, message size and rate limits, content length checks, report and mute tools backed by the moderation queue |

**Message path**

1. The client sends `msg` with a client-generated id.
2. `ws` validates membership and limits, then in one transaction increments the room's sequence and inserts the message (`UPDATE rooms.room_seq SET last_seq = last_seq + 1 ... RETURNING last_seq`, then insert). One sequence per room gives total order inside a room. Rooms are small, so per-room serialization is not a bottleneck.
3. After commit, the event is published to Redis channel `room:{id}`.
4. Every `ws` node with at least one subscriber to that room (reference-counted subscriptions) delivers it to its local connections.
5. Clients detect a gap by `seq`. On reconnect they send `sub` with `last_seq`, and the server replays from Postgres. If the gap is larger than 200 messages the server answers `resync` and the client reloads over REST.

Redis pub/sub is at-most-once, so it is only the fast path. Durability and replay come from Postgres, and a lost pub/sub message is repaired by the gap check. This keeps Redis disposable.

**Presence.** A key per user and room with a 60-second TTL, refreshed by heartbeats. If a node crashes its keys simply expire, so there is nothing to clean up. Join and leave events are debounced so a flaky connection does not spam the room. Counts are approximate by design.

**Shared timer.** The server is the clock. A room session stores `started_at`, `duration` and `state`. Clients estimate the offset between their clock and the server's from ping and pong timestamps and compute the remaining time locally. A 50-minute focus session therefore costs two events (start and end), not 3,000 ticks.

**Audio and video**

- **Phase 1:** one-to-one mentoring uses an external meeting link generated at booking. Rooms are text, presence, goals and the timer.
- **Phase 2:** a self-hosted LiveKit server (a WebRTC SFU written in Go). The API issues short-lived join tokens per room, LiveKit webhooks update attendance, and TURN is enabled for restrictive networks. Audio first, camera optional, simulcast on, and a cap on video participants per room.
- **Cost guardrail:** video egress is the biggest cost line (section 4), so concurrent video is limited by a feature flag that can be tightened live. Recording stays off by default.

**Operating the gateway**

- Raise file-descriptor limits and size memory at about 40 KB per connection, so 25K connections is about 1 GB per node.
- Autoscale on connection count, not CPU.
- On deploy, drain: stop accepting, send each client `reconnect` with a random delay up to 30 seconds, so thousands of clients do not reconnect at the same instant.
- If Redis is unavailable, the node delivers only to its own connections and flags rooms as degraded. Clients fall back to polling the messages endpoint every few seconds.

## 13. Multi-Device Sync and Offline Delivery

A student uses a phone and a laptop, sometimes offline. Both must converge on the same state without surprises. The design has one rule: the server holds the truth, and every device catches up from a cursor.

**Per-user change feed**

```sql
CREATE TABLE notify.user_cursor (user_id uuid PRIMARY KEY, next_seq bigint NOT NULL DEFAULT 1);

CREATE TABLE notify.sync_log (
  user_id    uuid   NOT NULL,
  seq        bigint NOT NULL,
  entity     text   NOT NULL,   -- notification, topic_progress, action_item, booking, room_invite
  entity_id  uuid   NOT NULL,
  op         text   NOT NULL CHECK (op IN ('upsert','delete')),
  version    int    NOT NULL,
  changed_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (changed_at, user_id, seq)
);
```

Whenever something a user should see changes, the same transaction takes the next `seq` for that user (`UPDATE notify.user_cursor SET next_seq = next_seq + 1 ... RETURNING`) and appends a row. Sequences are per user and gapless, so a device that holds cursor 812 can ask for everything after 812 and know it missed nothing.

- `GET /v1/sync?since={cursor}` returns `{cursor, changes[], has_more}`. Entries carry the entity id and version, and the client fetches full bodies only for what it needs.
- If a device is away longer than the log's retention (30 days), the server returns `410 resync` and the client does a full snapshot.
- Marking notifications read sends `up_to_seq`, which also writes a sync entry, so the badge clears on every other device.

**Delivery order for a notification**

1. The inbox row and sync entry are written first. They are the truth.
2. If the user has an active WebSocket on any device, it is delivered there and the push is skipped. Otherwise a Web Push is sent after a short delay, cancelled if a device acknowledges first. This prevents the same alert buzzing three devices.
3. Push payloads carry only an id. The service worker wakes, calls `/v1/sync`, and shows the notification. Content never travels through the push provider.
4. Dead push endpoints (HTTP 410) are pruned from `notify.devices`.
5. Offline devices pick everything up from their cursor on next open. The client de-duplicates by notification id.

**Offline writes from the PWA**

Mutations queue in IndexedDB with a client-generated `mutation_id` and replay through `POST /v1/sync/mutations` when the connection returns. The server applies them in order per entity and records the `mutation_id`, so replaying after a half-failed upload is harmless.

| Data | Offline behaviour | Conflict rule |
| --- | --- | --- |
| Topic status (todo, doing, done) | Queued | Applies if the base version matches. Otherwise the most recent change, ordered by server receipt time, wins |
| Topic notes | Queued | Append-only entries, so two devices never overwrite each other |
| Mission process log | Queued | Append-only entries with client ids and client times, plus a server receipt time |
| Mission draft text | Cached locally | Per-field version. On conflict both copies are kept and the student chooses |
| Simulation steps | Queued | Idempotent by step id |
| Room chat | Not queued beyond a short retry | Shown as failed to send |
| Booking, payment, capacity actions | Online only | Need inventory, so the UI says so |

Client clocks drift, so client timestamps are hints, and ordering decisions use the server's receipt time. Uploads of large files use resumable multipart uploads, so a dropped connection resumes instead of restarting.

**What this buys.** The inbox, badges and progress screens are consistent across devices, offline use works for the parts of the product where it matters (studying and logging work), and nothing offline can corrupt capacity or money.

## 14. Fanout, Media Storage and CDN Delivery

**Notification fanout**

| Audience | Strategy | Why |
| --- | --- | --- |
| One or a few recipients (booking reminder, review done) | Fan-out on write: one inbox row per recipient | Cheap, and the inbox query stays a single indexed read |
| A room (at most 50 members) | Redis pub/sub to gateway nodes | Small and ephemeral, durable copy already in Postgres |
| Large audience (a university announcement, a new roadmap, more than about 1,000 recipients) | Fan-out on read: one `broadcasts` row, each user's inbox merges broadcasts newer than their own cursor | Writing 50K rows for one announcement is wasteful and slow |
| Digests and campaigns | Batch job streams users in keyset chunks of 1,000 and enqueues one send job each | Bounded memory, restartable |

Channels are adapters behind one interface: in-app inbox, WebSocket, Web Push, email, and WhatsApp (P1, through a template-based provider). Each channel has its own outbound queue with provider rate limits, retries with backoff, a dead-letter queue, a suppression list and an unsubscribe path. A dedupe key `(user, type, entity, window)` prevents double sends. Quiet hours and per-type preferences are applied before enqueueing.

Example of a limit that shapes design: a digest to 1M users through a provider capped at 500 emails per second takes 2,000 seconds, about 33 minutes. Digests are therefore scheduled in advance and spread by time zone rather than fired at once.

**Media storage**

Files never pass through the API. The API only decides whether an upload is allowed and signs it.

1. `POST /v1/uploads/presign` with kind, size and content type. The API checks quota and an allowlist (size cap 25 MB in the MVP), writes a `media.objects` row in state `pending`, and returns a presigned `PUT` (or multipart parts for files over 8 MB). The key is `u/{user_id}/{yyyy}/{mm}/{uuid}`.
2. The client uploads straight to object storage.
3. A completion event enqueues a processing job: sniff the real type from magic bytes (not the extension), scan with ClamAV, strip image metadata, create thumbnails, then mark the object `available`.
4. Only `available` objects can be attached to a submission or profile. Objects stuck in `pending` for 24 hours are deleted.

**Access control for files**

- Private by default. A download is a short-lived (5 minutes) signed URL generated after an authorization check: the owner, the assigned reviewer, or an employer who has the student's consent.
- Public assets (avatars, artifacts a student chose to publish) are content-addressed and served through the CDN with long immutable caching.
- User-uploaded content is served from a separate cookieless domain with `Content-Disposition: attachment` for risky types, so an uploaded file can never run script in our app's origin. Uploaded code is scanned and never executed on our infrastructure.
- **Evidence integrity for code:** most code submissions are repository links. At submission time the system records the commit SHA and snapshots that commit into storage, so a student cannot change the work after it was reviewed.
- Lifecycle: objects move to cheaper storage after 90 days, and artifacts referenced by evidence are kept as long as the evidence exists. Account deletion removes the rest.

**CDN delivery**

| Content | Caching |
| --- | --- |
| Static app assets | Content-hashed filenames, cached for a year as immutable |
| Public Proof Profile pages | Rendered by Next.js, cached at the edge with stale-while-revalidate, purged by surrogate key (`profile:{handle}`) when evidence changes |
| Public API reads (catalog) | `ETag` and short `Cache-Control` |
| Images | Sizes generated at upload time, immutable URLs |
| Private API responses | `private, no-store`, never cached at the edge |

The CDN also hosts the WAF and bot protection. Public profiles attract scrapers, so edge rate limits and bot rules protect them, and employer access always goes through the authenticated, logged API. Choose a CDN provider with a presence near Cairo and the Gulf, and verify that with a real latency test.

## 15. Event-Driven Architecture and Batch Processing

A verified review has to change five other things: confidence, the gap report, the streak, a notification, and the search and cache layers. Doing all that inside the reviewer's request would make it slow and fragile. Instead the request records the fact once, and independent consumers react.

&#91;embedded content: evidence pipeline · 1 transaction, 1 relay, 5 consumers\]

**Transactional outbox.** The event is a row written in the same transaction as the business change, so either both exist or neither does. This removes the classic dual-write bug (database updated, event lost).

```sql
CREATE TABLE platform.outbox (
  id           bigserial,
  aggregate    text NOT NULL,
  aggregate_id uuid NOT NULL,
  agg_version  int  NOT NULL,
  type         text NOT NULL,
  payload      jsonb NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now(),
  published_at timestamptz,
  PRIMARY KEY (created_at, id)
) PARTITION BY RANGE (created_at);
```

The relay selects unpublished rows with `FOR UPDATE SKIP LOCKED`, publishes them using the outbox id as the broker's message id (JetStream deduplicates on it), and marks them published. Delivery is at-least-once, so consumers must tolerate duplicates.

**Two stages.**

- **MVP, no broker:** the relay enqueues one River job (a Postgres-backed Go job queue) per event and consumer. Retries, backoff and dead-letter come with the library, and there is nothing extra to operate.
- **Growth:** the relay publishes to NATS JetStream when fanout or consumer count makes polling Postgres expensive. Consumers move over one at a time, and the outbox stays the source of truth either way.

**Event contract**

- Envelope: `{id, type, version, occurred_at, aggregate, aggregate_id, agg_version, data}`. Schemas are JSON Schema files in the repository, checked in CI. Changes are additive only. Consumers ignore unknown fields.
- Events carry the aggregate version, and consumers ignore anything older than what they already applied. This makes them tolerant of reordering when several relay workers run.
- Consumers read current state from Postgres instead of trusting the payload for anything important.

**Consumer rules**

- Idempotent: either a natural upsert or recompute, or a `processed_events (consumer, event_id)` unique row inserted in the same transaction as the effect.
- Retries with exponential backoff and jitter, then a dead-letter stream with a dashboard and a replay tool. A poison message never blocks the stream.
- Where order per key matters (confidence per student and skill), partition by `student_id` so one student's events go to one worker at a time.
- Cross-module workflows, such as booking plus payment, are sagas: a state machine persisted in Postgres, with timeouts as scheduled jobs and compensations (release the hold, refund).

**Event catalog (abridged)**

| Event | Produced by | Consumed by |
| --- | --- | --- |
| `booking.confirmed` | Mentoring | Notifications, meeting link, pre-session brief, analytics |
| `payment.captured` | Payment | Mentoring (confirm), ledger |
| `submission.created` | Mission | Reviewer assignment, notifications |
| `verification.completed` | Verification | Evidence (append), notifications |
| `evidence.added` | Evidence | Confidence, gap report, streak, search and CDN purge, employer alerts (P2) |
| `room.session.ended` | Rooms | Attendance, streak |
| `mentor.updated` | Mentoring | Search, caches |
| `user.deleted` | Identity | Every module (erasure, section 17) |

**Batch and scheduled work**

Scheduled jobs run in `worker` using River's periodic jobs, with leader election handled by unique-job keys, so running several workers is safe.

| Job | Schedule | Notes |
| --- | --- | --- |
| Release expired booking holds | Every minute | Flips `held` to `expired` |
| Reviewer assignment sweep | Every 5 minutes | Re-queues submissions stuck without a reviewer |
| Streak rollover | Hourly, per time-zone cohort | Only users whose local midnight just passed |
| Confidence decay recompute | Nightly, in chunks | Keyset chunks by student |
| Weekly digest | Weekly, spread by time zone | Chunked, provider rate limited |
| Room counter reconciliation | Nightly | Repairs drifted `member_count` |
| Payment reconciliation | Daily | Ledger versus gateway settlement |
| Search reconciliation | Nightly | Document counts and sample hashes |
| Reviewer calibration stats | Weekly | Agreement between reviewers |
| Job-requirements freshness | Weekly | Flags stale requirements for review |
| Analytics export | Hourly | To the warehouse, never queried on the primary |
| Retention and cleanup | See section 17 |  |

**Rules for batch jobs:** work in keyset chunks with a checkpoint so a crash resumes, make each chunk idempotent, use a separate small connection pool so batches cannot starve the API, read from a replica when freshness allows, and expose progress and failures as metrics.

## 16. Encryption, Security and Rate Limiting

**Encryption and key management**

| Layer | Decision |
| --- | --- |
| In transit | TLS 1.2 or higher (1.3 preferred) everywhere, HSTS on public domains. Internal service-to-service mutual TLS when services are extracted |
| At rest | Encrypted database volumes and backups, object storage server-side encryption with a managed key (KMS) |
| Field level | Sensitive fields (phone number, anything identity-related we are legally allowed to hold) use envelope encryption: AES-256-GCM data keys wrapped by a KMS key, so a database dump alone reveals nothing. We collect the minimum |
| Payments | Card data never touches our systems. We keep only gateway tokens and references, which keeps us at the lightest PCI scope |
| Secrets | In a secret manager, injected at runtime, never in the repository or images. Rotation on schedule and on any suspicion |
| Signing keys | JWTs signed with an asymmetric key, `kid` in the header, JWKS endpoint, rotation every 90 days with an overlap period |
| Passwords (if email login exists) | Argon2id. Social login is preferred to reduce what we store |

**Sessions and tokens**

- Access tokens last 15 minutes. Refresh tokens are random, stored only as a hash, and rotated on every use. Using an old refresh token revokes the whole token family, which catches theft.
- WebSocket tickets are single-use and expire in 60 seconds.
- Webhooks are verified by HMAC signature with a timestamp tolerance, and deduplicated by event id.

**Application security**

- Authorization is deny-by-default, enforced in the domain layer, and covered by tests for every role against every sensitive route.
- SQL is written in sqlc, so queries are parameterized. The application database role cannot run DDL, and has no `UPDATE` or `DELETE` on evidence. Replicas and analytics use read-only roles.
- SSRF protection for anything that fetches a URL (repository snapshots): an allowlist of hosts, no private address ranges, short timeouts, size caps.
- Uploads are validated by content, scanned, and served from a separate cookieless domain (section 14).
- CORS is an explicit allowlist. If cookies are used, `SameSite` plus CSRF tokens. The Next.js app sets a strict Content Security Policy.
- Supply chain: `govulncheck`, dependency updates, secret scanning and a signed, minimal container image in CI.
- Administrators need MFA, use just-in-time elevated access, and every admin action is written to the append-only audit log.

**Privacy by design.** Employers only see students who opted in. Every employer view of a profile is logged and visible to the student. Deletion and export requests are implemented as events that every module handles (section 17). Retention is defined per table. Legal review of the Egyptian data-protection law happens before the employer features launch.

**Rate limiting**

Three layers, each catching a different thing:

1. **Edge (CDN and WAF):** per-IP bursts, bot rules and scraping protection on public profiles.
2. **Ingress:** a coarse global per-IP limit and connection caps.
3. **Application:** a per-identity token bucket in Redis, with a cost per route (search costs more than a read of one record).

Token buckets allow short bursts while holding the average rate, which matches how people use an app. The check and the refill must be atomic across all API nodes, so it runs as one Lua script in Redis, using the Redis clock so nodes cannot disagree.

```lua
-- KEYS[1] bucket key | ARGV: capacity, refill_per_sec, cost
local t   = redis.call('TIME')
local now = tonumber(t[1]) * 1000 + math.floor(tonumber(t[2]) / 1000)
local d   = redis.call('HMGET', KEYS[1], 'tokens', 'ts')
local tokens = tonumber(d[1]) or tonumber(ARGV[1])
local ts     = tonumber(d[2]) or now
tokens = math.min(tonumber(ARGV[1]), tokens + (now - ts) / 1000 * tonumber(ARGV[2]))
local ok = tokens >= tonumber(ARGV[3])
if ok then tokens = tokens - tonumber(ARGV[3]) end
redis.call('HSET', KEYS[1], 'tokens', tokens, 'ts', now)
redis.call('PEXPIRE', KEYS[1], 120000)
return {ok and 1 or 0, math.floor(tokens)}
```

| Route class | Key | Limit | When exceeded |
| --- | --- | --- | --- |
| Login and token exchange | IP and account | 5 per minute, 20 per hour | `429`, increasing delay, then a challenge |
| Token refresh | User | 30 per hour | `429` |
| Create booking | User | 10 per minute | `429` |
| Search | User or IP | 60 per minute | `429` |
| Upload presign and submissions | User | 20 per hour | `429` |
| Room join | User | 30 per hour | `429` |
| Room messages | Connection | 10 per second, burst 20 | Message dropped with an error event |
| Employer candidate search | Organization | 100 per hour plus a daily result cap | `429`, upgrade path |
| Employer invitations | Organization, and per student | Daily cap per organization, and a student receives at most 3 invitations a week from all companies | `429` or silently queued |
| Public profile views | IP, at the edge | 120 per minute | Edge block |
| Payment webhooks | Provider signature, IP allowlist | None | Rejected if unsigned |

Responses carry `RateLimit-Limit`, `RateLimit-Remaining` and `Retry-After`. **If Redis is down:** general routes fall back to a conservative in-process limiter (fail open), while login, payments and employer search fail closed, because abuse there is costly.

## 17. Partitioning, Retention and Cleanup Jobs

Data that is only appended and expires is best removed by dropping a whole partition, which is instant, instead of deleting millions of rows, which bloats tables and stresses the primary.

| Data | Retention | Mechanism |
| --- | --- | --- |
| `idempotency_keys` | 48 hours | Daily partitions, drop partitions older than two days |
| `outbox` (published) | 7 days | Daily partitions, drop after 7 days. Unpublished rows are alerted on long before that |
| `notifications` | 90 days | Monthly partitions, drop the oldest |
| `sync_log` | 30 days | Weekly partitions. Devices older than that get a full resync |
| Room messages | 30 days | Weekly partitions |
| `process_log` | 12 months hot, then archived | Monthly partitions, detach, export to object storage, drop |
| `audit_log` | At least 2 years **\[confirm with counsel\]** | Monthly partitions, archive, then drop |
| `evidence_items` | While the account exists | Never deleted by jobs. Handled by the account-deletion flow |
| Pending uploads | 24 hours | Hourly job deletes objects and rows still `pending` |
| Expired booking holds | Flip after 10 minutes, row kept 30 days | Per-minute job, then batched delete |
| Refresh tokens | Expiry plus 7 days | Batched delete |
| WebSocket tickets and presence | 60 seconds | Redis TTL, no job |
| Analytics events | 13 months in the warehouse | Warehouse retention policy |

**Partition management**

- `pg_partman` (or a small scheduled job) creates partitions three months ahead. A missing future partition makes inserts fail, so an alert fires if fewer than 30 days of partitions exist ahead.
- Dropping goes through `DETACH PARTITION ... CONCURRENTLY`, then archive, then `DROP`.
- Monthly partitions keep each one a manageable size at the volumes in section 4 (for example the process log is about 60 GB a month at the scale phase).

**Batched deletes** (anything not partitioned): delete by key in chunks of a few thousand rows, sleep between chunks, run off-peak, never hold a long transaction, and watch table bloat and autovacuum.

**Account deletion and export**

1. A user requests deletion. The account becomes `deleted` immediately, sessions are revoked, and public profile pages are purged from the CDN.
2. After a 30-day grace period (the user can cancel), `user.deleted` is published.
3. Every module implements `EraseUser(ctx, userID)`, idempotent and tested. Each reports completion, and any failure goes to the dead-letter queue and alerts.
4. Exceptions are explicit and minimal: the payment ledger is kept for accounting law, and evidence references are either anonymized or removed according to the legal decision.
5. Export requests use the same module interfaces to assemble a file for the user.

**With sharding.** Every cleanup job iterates over shards, and partition management runs per physical cluster. Jobs are written against a repository interface from the start so this does not change their logic.

## 18. Failure Handling and Global Scaling

Every dependency will fail eventually. The design question is what the user sees when it does, and whether the failure stays contained or spreads.

**Failure modes and the planned behaviour**

| Dependency | Failure | Behaviour | Recovery |
| --- | --- | --- | --- |
| Postgres primary | Crash or zone loss | Managed failover to the synchronous standby. Writes return `503` with `Retry-After` for the short gap, reads continue from replicas, clients retry safely thanks to idempotency | Automatic, then review |
| Postgres replica | High lag | Reads route to the primary above a lag threshold | Replica catches up or is replaced |
| Redis | Down | Caches bypassed with a limiter protecting Postgres, rate limiting falls back to in-process, presence degrades, Rooms switch to polling | Cache refills, presence rebuilds from heartbeats |
| Broker (NATS) | Down | Outbox rows accumulate, consumers pause, nothing is lost. Alert when the oldest unpublished row is over 2 minutes old | Relay catches up |
| Object storage | Errors | Uploads fail with a clear retry message, drafts are kept locally, downloads retry | Resume uploads |
| Payment gateway | Timeouts or outage | Circuit opens. Paid booking is paused with a message while free sessions continue. Webhooks that arrive late are processed in order | Reconciliation job repairs half-finished payments |
| Email, push, WhatsApp providers | Errors or rate limits | Per-channel queue with backoff, a second provider for email, inbox always written first | Retries, dead-letter for review |
| Search cluster | Down | Fallback to Postgres search for mentors, roadmaps and missions. Candidate search shows a temporary message | Reindex if needed |
| Meeting link or video provider | Failure | New link generated, or fallback provider | Manual if both fail |
| A `ws` or `api` node, or a zone | Crash | Health checks remove it, clients reconnect and resume from `last_seq` | Autoscaling replaces |
| A bad deploy | Regression | Canary stage with automatic rollback, flag kill switch for the feature | Rollback in minutes |
| A poison event | Consumer keeps failing | Dead-letter after retries, stream continues | Fix, then replay |

**Resilience patterns used everywhere**

- **Deadlines:** every request has a context deadline (10 seconds overall), every database call 5 seconds, every outside call 3 seconds, and the remaining budget is passed down so a slow dependency cannot hold a request forever.
- **Retries:** only for idempotent operations, with exponential backoff and jitter, and a retry budget (retries may add at most 10% extra traffic) so a struggling dependency is not buried.
- **Circuit breakers** (`gobreaker`) per dependency, with a clear fallback or error for each.
- **Bulkheads:** separate connection pools and limiters for `api`, `ws`, workers and batch jobs, so a batch cannot starve interactive traffic.
- **Load shedding:** when CPU or queue depth passes a threshold, low-priority routes return `503` with `Retry-After` first. Priority order: authentication, payments and bookings, then core screens, then search, then recommendations and digests.
- **Graceful degradation:** the dashboard is composed of independent sections. If one fails, the response includes the others plus a `degraded` list, instead of failing entirely.
- **Thundering herd control:** `singleflight` on cache misses, jittered TTLs, jittered client reconnects.
- **Health checks:** liveness (process is up) is separate from readiness (can reach Postgres and critical dependencies). Shutdown on SIGTERM marks the node not ready, drains connections, and finishes in-flight work within 30 seconds.

**Backups and recovery**

- Continuous WAL archiving and daily base backups, with point-in-time recovery for the last 14 days. A copy is kept in a second region.
- A monthly restore drill rebuilds a copy in staging, runs integrity checks (row counts, evidence references, a sample of derived projections), and records the measured recovery time.
- Derived data (confidence, gap reports, search, caches) is rebuilt by replaying evidence and events. Rehearsing that rebuild proves the system can recover from a corrupted projection.
- Runbooks exist for: primary failure, region loss, accidental deletion (point-in-time restore), leaked credentials (rotation), and a stuck outbox.
- Twice a year a game day breaks something on purpose in staging: kill the primary, kill Redis, fail the payment gateway.

**Alerts that matter** (alert on symptoms and budgets, not on every metric): SLO burn rate on error and latency (fast and slow windows), outbox oldest-event age, replication lag, dead-letter depth, queue lag, partitions-ahead count, certificate expiry, backup success, disk growth forecast.

**Global scaling.** Growth beyond one region follows section 11: more stateless replicas first, then regional read replicas and read-only API nodes, then a second full region only for disaster recovery or measured latency pain. Writes stay single-primary. Per-region capacity is planned from the same math as section 4, and each region keeps its own cache, WebSocket gateways and search replicas.

## 19. Feature Flags and Rollouts

Flags let the team ship code continuously while deciding separately who sees it. There are four kinds, and mixing them is how flag systems rot.

| Kind | Purpose | Lifetime | Example |
| --- | --- | --- | --- |
| Release | Hide unfinished or risky work, roll out gradually | Days to weeks, then removed | `missions.team_sprints` |
| Operational (kill switch) | Turn a costly or risky part off instantly | Permanent | `rooms.video_enabled`, `notify.whatsapp_enabled`, `search.use_engine` |
| Experiment | A/B tests with logged exposure | Weeks | `onboarding.simulation_first` |
| Entitlement | What a plan or role includes | Permanent | Pro features, employer access. Kept as entitlements, referenced by flag rules, not mixed in |

**Design**

```sql
CREATE TABLE platform.flags (
  key         text PRIMARY KEY,
  kind        text NOT NULL CHECK (kind IN ('release','ops','experiment')),
  enabled     boolean NOT NULL DEFAULT false,
  rollout_bps int NOT NULL DEFAULT 0 CHECK (rollout_bps BETWEEN 0 AND 10000),
  rules       jsonb NOT NULL DEFAULT '[]',   -- targeting: user ids, roles, orgs, tracks, locale, plan
  owner       text NOT NULL,
  expires_at  date,
  version     int NOT NULL DEFAULT 1,
  updated_at  timestamptz NOT NULL DEFAULT now()
);
```

- **Deterministic bucketing:** `bucket = hash(flag_key + ":" + subject_id) mod 10000`, and the flag is on when the bucket is below `rollout_bps`. The same user always gets the same answer, raising the percentage only adds users, and each flag has its own salt so cohorts are independent.
- **Evaluation is local:** every `api` and `worker` keeps an in-memory snapshot, refreshed by polling every 15 seconds and by an invalidation message. Checking a flag costs microseconds and never makes a network call on the request path.
- **Targeting rules** run before the percentage: explicit allow and deny lists, then role, organization (a pilot university), track, locale and plan.
- **The client never gets rules.** The backend resolves the flags for the current user and returns the result in the bootstrap response, so the Next.js app (including server rendering) only sees on or off.
- **Interface:** the code depends on a small interface, ideally the OpenFeature one, so the in-house table can be swapped for Unleash, Flagsmith or GrowthBook later without touching callers.

```go
type Subject struct {
	UserID, OrgID, Track, Locale, Plan string
	Roles                              []string
}

type Flags interface {
	Bool(ctx context.Context, key string, s Subject, def bool) bool
}

func bucket(flagKey, subjectID string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(flagKey + ":" + subjectID))
	return h.Sum32() % 10000
}
```

**Governance.** Every flag has an owner and an expiry. CI warns when a release flag has sat at 100% for more than 30 days (remove it) or is past its expiry. Every change is written to the audit log, and production changes to kill switches need two people. Default is always the safe state (off for new features, on for kill switches), so a failed flag load degrades to known behaviour.

**Rollout playbook**

| Stage | Audience | Gate to continue |
| --- | --- | --- |
| 0. Dark launch | Code deployed, flag off. Dual-write or shadow-read where the change touches data | Tests pass, no change in production metrics |
| 1. Internal | Staff accounts | No errors in logs, manual walkthrough done |
| 2. Pilot cohort | One university or a list of mentors | Feedback collected, key metric not worse |
| 3. Percentage ramp | 1%, 5%, 25%, 50%, 100% | At each step, error rate, latency and the feature's key metric are inside bounds. Out of bounds halts the ramp and can auto-disable |

**Rolling out risky backend changes**

- **Schema changes use expand and contract:** add the new column or table (compatible with old code), deploy code that writes both, backfill, switch reads behind a flag, then drop the old structure in a later release. No deploy ever requires a table lock or breaks the previous version.
- **New search engine:** run queries against both, compare results offline (shadow), then switch by flag.
- **New confidence formula:** compute it in parallel into a shadow column from the immutable evidence, compare against the current one, then switch. Immutable evidence makes this a replay, not a risk.
- **New payment or video provider:** route a small cohort first, with the old provider kept warm as the fallback.

**Kill switches to build before launch:** disable video in Rooms, pause employer invitations, switch search to the Postgres fallback, pause a notification channel, put the API in read-only mode, tighten rate limits globally, disable simulations or missions, and pause paid bookings.

**Experiments.** The first evaluation of an experiment flag writes an exposure event (flag, variant, user, time) to analytics. Without exposure logs a result cannot be trusted, so the sample ratio is checked before any conclusion is drawn.

Deployment itself (rolling or blue-green with a canary and automatic rollback) is separate from flags, and covered in section 20.

## 20. Observability, Deployment and Go Project Structure

**Observability**

| Signal | Approach |
| --- | --- |
| Traces | OpenTelemetry in every binary. Every request and job gets a trace id that appears in logs and error reports. Keep all errors and slow requests, sample the rest |
| Metrics | Prometheus format. RED metrics (rate, errors, duration) per route, USE metrics (utilization, saturation, errors) per resource, plus product-health metrics: outbox oldest-event age, queue depth, replica lag, WebSocket connections, booking conflict rate, review turnaround, dead-letter depth |
| Logs | Structured JSON with `log/slog`, carrying `request_id`, `trace_id` and a hashed user id. No personal data and no tokens in logs |
| Database | `pg_stat_statements` reviewed weekly, `auto_explain` for slow statements, a slow-query budget per route |
| Errors | Error tracking (for example Sentry) with release tags, so a regression is tied to a deploy |
| Synthetic checks | A scripted booking and a scripted simulation run against production every few minutes with a test mentor |
| SLOs | Defined from section 3, with burn-rate alerts. A release freezes when a budget is spent |

**Deployment**

- Containers built in multi-stage Docker builds into minimal images, one image per binary.
- Run on a managed container platform (ECS or Fargate, Cloud Run, or a small managed Kubernetes cluster). Prefer the simplest managed option until there are enough services to justify cluster operations.
- Managed PostgreSQL, Redis and object storage. A small team's time is better spent on the product than on running databases.
- Infrastructure as code (Terraform or OpenTofu), with separate local, staging and production environments. Local development is one `docker compose up` with Postgres, Redis, NATS, an S3-compatible store (MinIO) and a mail catcher.
- Configuration through environment variables, validated at startup so a bad config fails fast.
- **CI pipeline:** lint (`golangci-lint`, with import-boundary rules), unit and integration tests, `sqlc generate` must leave no diff, OpenAPI breaking-change check, migration dry run, `govulncheck`, build images, deploy to staging, smoke tests, then promote with a canary and automatic rollback on SLO regression.
- Migrations run as a separate step before the new code (expand), and the contract step ships in a later release.

**Testing strategy.** Integration tests run against a real PostgreSQL started by `testcontainers-go`, because the guarantees that matter live in the database (exclusion constraints, guarded updates, triggers). Concurrency tests fire many goroutines at the same operation and assert the invariant: 100 simultaneous bookings of one slot must produce exactly one success, and 100 joins of a 10-seat room exactly 10. Event schemas have contract tests. Load tests (k6) replay the traffic model from section 4. The monthly restore drill doubles as a test of the backup.

**Project structure**

```
/cmd/api  /cmd/ws  /cmd/worker  /cmd/migrate        entry points, wiring only
/internal/platform/                                  shared plumbing
    db  cache  events  outbox  jobs  ratelimit  flags  auth  httpx  obs  config
/internal/modules/
    identity  catalog  learning  sim  mission  verify  evidence
    mentoring  rooms  notify  payment  search  admin  employer
      domain/      entities and rules, no I/O
      app/         use cases, the module's public Go interface
      adapters/    postgres (sqlc), http handlers, event publishers and consumers
/api/openapi.yaml                                    the contract
/migrations/<module>/                                one folder per module schema
/events/schemas/                                     JSON Schema per event
/deploy/   /docs/adr/                                infrastructure and decision records
```

**Boundary rules, enforced in CI**

- Dependencies point inward: `adapters` depend on `app`, `app` on `domain`, never the reverse.
- A module talks to another only through its `app` interface or through events. No cross-module imports of `adapters`, and no SQL touching another module's schema.
- Each module owns its schema and migrations. The shared kernel is tiny (ids, money, time, errors).
- A module that later needs its own deployment is lifted out along these seams. That is the whole reason for the rules.

**Suggested libraries** (all well-established; confirm versions when starting)

| Need | Choice |
| --- | --- |
| HTTP router | `chi` |
| API contract and generated server | OpenAPI 3.1 with `oapi-codegen` |
| PostgreSQL | `pgx` v5, `sqlc` for typed queries |
| Migrations | `goose` or Atlas |
| Jobs | River (Postgres-backed queue) |
| WebSocket | `coder/websocket` |
| Redis and NATS | `go-redis`, `nats.go` |
| Resilience | `sony/gobreaker`, `golang.org/x/sync/singleflight` |
| IDs | `google/uuid` with UUIDv7 |
| Observability | OpenTelemetry SDK, `log/slog` |
| Testing | `testcontainers-go`, `testify` |
| Flags | Own table behind the OpenFeature interface |

## 21. Phased Roadmap, Risks and Open Decisions

**Backend phases mapped to the FRD**

| Phase | FRD alignment | Backend scope | Infrastructure | Exit criteria |
| --- | --- | --- | --- | --- |
| B1: MVP | FRD phase 1 (all P0) | `identity`, `catalog` and CMS, `learning`, `sim` (scripted scenarios), `mission` (simulated missions), `verify` (mentor and peer review), `evidence` and Proof Profile, `mentoring` (free booking, external meeting links), `rooms` (text, presence, timer, goals), `notify` (inbox, email, WebSocket), `admin`, outbox and River jobs, Postgres search, in-house flags | One region, managed multi-AZ Postgres, Redis, object storage, CDN, baseline observability, monthly restore drill | A student can go from simulation to a verified evidence item; reviewer turnaround acceptable; concurrency tests green |
| B2: Monetize and harden | FRD phase 2 (P1) | `payment` and ledger, packages and Pro entitlements, Live Defense scheduling, Quick Match, peer mock interviews, WhatsApp channel, reviewer calibration, anti-cheating, NATS JetStream, read replicas, LiveKit audio for Rooms, OpenSearch if Arabic relevance demands it | Synchronous standby, replicas, broker cluster, SLO alerting, game days | Paid conversion measured, SLOs met for a full month, DR restore proven |
| B3: Employers and scale | FRD phase 3 (P2) | `employer` module, candidate search, invitations and paid trials, university dashboards, warehouse and Career Intelligence, second-region standby, sharding readiness (repository interfaces already shard-aware) | OpenSearch cluster, warehouse, DR region | Employers paying, trust metrics (agreement between reviewers) stable |

The order inside each phase matters: build the constraint and the test for an invariant (booking, seats, evidence immutability) before the feature on top of it.

**Risks**

| Risk | Impact | Mitigation |
| --- | --- | --- |
| Building scale infrastructure too early | Slows the MVP and burns a small team | Every scaling step in this document has a trigger. Nothing is built before its trigger fires |
| Postgres as queue and search outgrows its role | Latency, contention | Both sit behind interfaces. Triggers to move are written down (sections 10 and 15) |
| Human review capacity is the true bottleneck (section 4) | Slow verification, weak product | Data model supports peer review and automated checks. Reviewer capacity is an inventory with limits and metrics |
| Video cost | Surprise bills | External links first, concurrent-video cap behind a kill switch |
| Arabic search quality | Poor mentor and roadmap discovery | Normalization with a golden set of test queries, then an Arabic analyzer when the set shows failures |
| Employers do not trust the evidence | No revenue from the employer side | Immutability, audit trail, calibration, explainable confidence |
| Junior-heavy team operating a distributed system | Outages, slow fixes | Modular monolith, managed services, strong CI, runbooks, game days |
| Single point of failure in Postgres | Total outage or data loss | Synchronous standby, PITR, cross-region copy, monthly restore drills |
| Data-protection and payments law | Fines, blocked launch | Legal review before payments and before the employer module |
| Vendor lock-in | Costly migration | Thin adapters for storage, payments, push, email and video |

**Decisions needed from you** (each becomes a short architecture decision record)

1. Cloud provider and region. Run a latency test from Cairo, Riyadh and Dubai, and check residency requirements.
2. Managed PostgreSQL versus self-managed. The recommendation here is managed.
3. Container platform: a managed container service or Kubernetes.
4. Identity: backend-issued tokens as described, or a managed identity provider.
5. Payment gateway that supports Egyptian cards and wallets, and its webhook and refund behaviour.
6. Video: which meeting-link provider for the MVP, and whether LiveKit self-hosted or hosted later.
7. Search engine when the time comes: OpenSearch or Elasticsearch (their licenses differ, so check what suits you).
8. Broker when the time comes: NATS JetStream or Kafka. NATS is recommended for a team this size.
9. Repository layout: one repository for backend and Next.js, or two.
10. Whether the Next.js app calls the API directly or acts as a backend-for-frontend.
11. Retention periods and the account-deletion policy, with legal input.
12. Who owns operations (on-call, runbooks) and the expected team size, which decides how much to automate early.
