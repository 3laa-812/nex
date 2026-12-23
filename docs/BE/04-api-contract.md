# 04 — API Contract (MVP)

The contract is authored in `api/openapi.yaml` (OpenAPI 3.1) **before** code. This file defines the conventions and the endpoint inventory the OpenAPI file must contain. Server stubs and the TypeScript client are generated from it, so the Next.js frontend gets typed calls.

## 1. Conventions

| Topic | Rule |
| --- | --- |
| Base path | `/v1`. Breaking changes mean `/v2`. Additive changes (new optional fields, new endpoints) stay in `/v1` |
| Format | JSON, `camelCase` fields, UTF-8. Ids are UUID strings. Timestamps are RFC 3339 in UTC (`2027-01-10T10:00:00Z`). Dates are `YYYY-MM-DD` |
| Localised content | Authored content (names, descriptions) is returned as a single string chosen by `Accept-Language` (`ar` default, falls back to `en`). Admin endpoints use full objects `{"ar": "...", "en": "..."}` |
| Auth | `Authorization: Bearer <accessToken>`. Public endpoints are marked **public** below |
| Pagination | Keyset. Request `?limit=20&cursor=<opaque>`. Response `{ "items": [...], "nextCursor": "..." \| null }`. Default 20, max 100 |
| Errors | `application/problem+json` (RFC 9457), see section 3 |
| Idempotency | Header `Idempotency-Key: <uuid>` on routes marked **idem**. Same key and same body returns the stored response with `Idempotent-Replayed: true`. Same key with a different body is `422 idempotency_key_reuse`. An attempt still running is `409 request_in_progress` with `Retry-After` |
| Optimistic concurrency | Editable resources return `ETag: "<version>"`. Updates send `If-Match: "<version>"`. Stale version is `412 version_conflict` |
| Rate limits | Headers `RateLimit-Limit`, `RateLimit-Remaining`, `Retry-After` on `429` |
| Tracing | Response carries `X-Request-Id`. Clients may send their own, it is echoed back |
| Caching | Only public catalog and profile responses carry `Cache-Control` and `ETag`. Everything else is `private, no-store` |
| Unknown fields | Ignored on input (forward compatibility). Never removed from output within a version |

## 2. Authentication flow

- `POST /v1/auth/exchange` takes a provider proof (Google ID token verified against Google's keys) and returns our tokens. The Next.js app (NextAuth) only handles the sign-in UI and stores these tokens.
- Access token: signed JWT (EdDSA), 15 minutes, claims `sub` (user id), `roles`, `iat`, `exp`, `jti`. Keys published at `/.well-known/jwks.json` with `kid`, rotated every 90 days with overlap.
- Refresh token: random 256-bit, stored hashed, rotated on every use. Reusing an old refresh token revokes the whole family.
- WebSocket: `POST /v1/ws/ticket` returns a single-use ticket (60 s) bound to the user (and room for room sockets).

## 3. Errors

```json
{
  "type": "https://nex.app/problems/slot_taken",
  "title": "This time is no longer available",
  "status": 409,
  "code": "slot_taken",
  "detail": "Another booking overlaps this time.",
  "requestId": "01JH...",
  "errors": { "start": "overlaps an existing booking" }
}
```

| Status | Code | When |
| --- | --- | --- |
| 400 | `bad_request`, `validation_failed` | Malformed body, field validation (field map in `errors`) |
| 401 | `unauthenticated`, `token_expired`, `token_invalid` | Missing or bad credentials |
| 403 | `forbidden`, `role_required`, `not_owner` | Authenticated but not allowed |
| 404 | `not_found` | Missing, or hidden for privacy |
| 409 | `slot_taken`, `room_full`, `team_full`, `already_exists`, `invalid_state`, `request_in_progress`, `already_reviewed` | Conflicts with current state |
| 410 | `sync_expired` | Sync cursor older than retention, client must resync |
| 412 | `version_conflict` | `If-Match` mismatch |
| 413 | `payload_too_large` | Body or upload too large |
| 415 | `unsupported_media_type` | Upload type not allowed |
| 422 | `idempotency_key_reuse`, `business_rule_violated` | Request understood but rejected |
| 429 | `rate_limited` | Limit exceeded, `Retry-After` set |
| 500 | `internal_error` | Unexpected, request id for support |
| 503 | `unavailable`, `read_only_mode` | Dependency down or maintenance, `Retry-After` set |

## 4. Endpoint inventory

Roles: `anon` public, `user` any authenticated user, `student`, `mentor`, `reviewer`, `admin`. **idem** means `Idempotency-Key` required. **etag** means `If-Match` supported.

### 4.1 Identity and profiles

| Method and path | Role | Notes |
| --- | --- | --- |
| `POST /v1/auth/exchange` | anon | Google ID token in, tokens and user out. Creates the user on first login |
| `POST /v1/auth/refresh` | anon | Rotates the refresh token |
| `POST /v1/auth/logout` | user | Revokes the token family |
| `GET /v1/me/bootstrap` | user | One call for the app shell: user, roles, resolved feature flags, unread count, sync cursor |
| `GET /v1/me`, `PATCH /v1/me` | user | `displayName`, `locale`, `timezone`, `handle` (unique, validated) |
| `GET /v1/me/student-profile`, `PUT /v1/me/student-profile` | user | etag. Onboarding fields |
| `POST /v1/mentor-applications` | user | Submit mentor application (kind, headline, tracks, proof links) |
| `GET /v1/me/mentor-profile`, `PUT /v1/me/mentor-profile` | mentor | etag |
| `POST /v1/ws/ticket` | user | Single-use WebSocket ticket |

### 4.2 Catalog and roadmaps

| Method and path | Role | Notes |
| --- | --- | --- |
| `GET /v1/tracks` | anon | Cacheable |
| `GET /v1/skills?trackId=`, `GET /v1/job-roles?trackId=` | anon | Cacheable |
| `GET /v1/roadmaps?trackId=`, `GET /v1/roadmaps/{id}` | anon | Published version only, `ETag` = version, cacheable |
| `POST /v1/roadmap-advisor/recommendations` | student | Body: answers. Returns up to 3 roadmaps, each with `score` and `reasons[]` |
| `POST /v1/roadmap-topics/{topicId}/flags` | student | `hard`, `outdated`, `broken_link` |

### 4.3 Learning

| Method and path | Role | Notes |
| --- | --- | --- |
| `POST /v1/me/roadmaps` | student | Start a roadmap `{roadmapId, targetDate?}`. idem |
| `GET /v1/me/roadmaps`, `GET /v1/me/roadmaps/{id}` | student | Includes progress per topic |
| `PUT /v1/me/roadmaps/{id}/topics/{topicId}` | student | `{status}`. etag |
| `POST /v1/me/topics/{topicId}/notes` | student | `{clientId, body}`. Idempotent by `clientId` |
| `GET /v1/me/dashboard` | student | Aggregate (progress, streak, sessions, action items) with a `degraded` list when a section failed |
| `GET /v1/me/streak` | student | Current, longest, freezes left |
| `GET /v1/me/gap-report?roleId=` | student | Reads the projection. 404 until computed |

### 4.4 Simulations

| Method and path | Role | Notes |
| --- | --- | --- |
| `GET /v1/simulations?trackId=`, `GET /v1/simulations/{id}` | student | Published only. Script steps returned without answers |
| `POST /v1/simulations/{id}/runs` | student | Starts a run |
| `POST /v1/simulation-runs/{runId}/steps` | student | `{stepKey, decision}`. Idempotent by `stepKey`. Returns next step |
| `POST /v1/simulation-runs/{runId}/complete` | student | Ends the run |
| `POST /v1/simulation-runs/{runId}/reflection` | student | `{enjoyed, stress, repeatIt, note?}` |
| `GET /v1/me/career-fit` | student | Report, or `{ready:false, runsNeeded:n}` |

### 4.5 Missions and uploads

| Method and path | Role | Notes |
| --- | --- | --- |
| `GET /v1/missions?trackId=&skillId=&cursor=`, `GET /v1/missions/{id}` | student | Published only |
| `POST /v1/missions/{id}/enrollments` | student | idem |
| `POST /v1/missions/{id}/teams`, `POST /v1/teams/{id}/join`, `DELETE /v1/teams/{id}/members/me` | student | Seat claim is atomic, `team_full` on overflow |
| `POST /v1/uploads/presign` | student | `{kind, contentType, sizeBytes, sha256?}` returns `{uploadId, url, headers, expiresAt}` or multipart parts |
| `POST /v1/uploads/{id}/complete` | student | Triggers processing, returns `state: pending` |
| `POST /v1/submissions` | student | idem. `{missionId, summary, repoUrl?, commitSha?, artifacts[]}`. Creates `submitted` submission |
| `GET /v1/submissions/{id}` | student, reviewer, mentor | Owner, assigned reviewer, or admin |
| `POST /v1/submissions/{id}/process-log` | student | `{clientId, kind, body, occurredAt}`. Idempotent by `clientId`. Allowed before and after submission until verified |
| `POST /v1/submissions/{id}/resubmit` | student | Only from `needs_revision` |

### 4.6 Verification and evidence

| Method and path | Role | Notes |
| --- | --- | --- |
| `GET /v1/reviewer/queue` | reviewer | Keyset paginated assignments |
| `GET /v1/reviewer/assignments/{id}` | reviewer | Submission, process log, rubric |
| `POST /v1/submissions/{id}/reviews` | reviewer | idem. `{rubricId, scores, verdict, feedback}` |
| `PUT /v1/me/reviewer-settings` | reviewer | `{weeklyCap, skillIds}` |
| `GET /v1/me/evidence?skillId=`, `GET /v1/me/skills` | student | Evidence list and skill confidence map |
| `PATCH /v1/me/profile-settings` | student | `{visibility, hiddenSkillIds}` |
| `GET /v1/profiles/{handle}` | anon | Only if visibility allows. Cacheable at the edge, purged on `evidence.added` |

### 4.7 Mentoring

| Method and path | Role | Notes |
| --- | --- | --- |
| `GET /v1/mentors?trackId=&q=&language=&kind=&cursor=` | user | Search v1 |
| `GET /v1/mentors/{id}` | user | Card and details |
| `GET /v1/mentors/{id}/availability?from=&to=` | user | Free slots for a window of at most 60 days, cached 30 s |
| `PUT /v1/me/availability` | mentor | Rules and time off |
| `POST /v1/bookings` | student | idem. `{mentorId, start, minutes, kind, intake}`. `409 slot_taken` on overlap |
| `GET /v1/me/bookings?state=&cursor=`, `GET /v1/bookings/{id}` | student, mentor | Participants only |
| `POST /v1/bookings/{id}/cancel` | student, mentor | Free until 24 h before start (**[ASSUMPTION]**) |
| `PUT /v1/bookings/{id}/notes` | student, mentor | etag |
| `POST /v1/bookings/{id}/action-items`, `PATCH /v1/action-items/{id}` | mentor, student | Mentor creates, student marks done |
| `POST /v1/bookings/{id}/complete`, `POST /v1/bookings/{id}/no-show` | mentor | Only after the start time |
| `POST /v1/bookings/{id}/feedback` | student, mentor | `{rating, wouldRebook?, comment?}` |

### 4.8 Rooms

| Method and path | Role | Notes |
| --- | --- | --- |
| `GET /v1/rooms?kind=&subject=&cursor=`, `POST /v1/rooms`, `GET /v1/rooms/{id}` | user | Create: kind, title, capacity, visibility |
| `POST /v1/rooms/{id}/join` | user | Atomic seat claim, optional `{inviteCode}` for invite rooms. Returns `{wsTicket, lastSeq}`. `409 room_full` |
| `POST /v1/rooms/{id}/close` | host | Close the room; frees the active-room limit |
| `POST /v1/rooms/{id}/leave` | user | Frees the seat |
| `POST /v1/rooms/{id}/members/{userId}/mute`, `DELETE /v1/rooms/{id}/members/{userId}` | host | Mute/unmute or remove a member; removal frees the seat |
| `GET /v1/rooms/{id}/messages?afterSeq=&limit=` | member | Replay and polling fallback |
| `POST /v1/rooms/{id}/sessions` | host | Schedule |
| `POST /v1/room-sessions/{id}/start`, `POST /v1/room-sessions/{id}/end` | host | Server-authoritative timer |
| `PUT /v1/room-sessions/{id}/goal`, `POST /v1/room-sessions/{id}/checkin` | member | Goal at start, check-in at end |

### 4.9 Notifications, sync, devices

| Method and path | Role | Notes |
| --- | --- | --- |
| `GET /v1/notifications?cursor=` | user | Inbox |
| `POST /v1/notifications/read` | user | `{upToSeq}` |
| `GET /v1/sync?since={cursor}` | user | `{cursor, changes[], hasMore}` or `410 sync_expired` |
| `POST /v1/sync/mutations` | user | Batch of offline mutations, each with `mutationId`. Applied in order, idempotent |
| `PUT /v1/me/notification-preferences` | user | Per type and channel, quiet hours |
| `POST /v1/me/devices`, `DELETE /v1/me/devices/{id}` | user | Web push subscription |

### 4.10 Search, reports, admin

| Method and path | Role | Notes |
| --- | --- | --- |
| `GET /v1/search?q=&type=mentors\|roadmaps\|missions\|rooms` | user | One type per request |
| `POST /v1/reports` | user | Report a user, room, message, review or submission (stub in M10, stored in M13) |
| `GET /v1/admin/mentor-applications`, `POST /v1/admin/mentor-applications/{id}/approve\|reject` | admin | Audited |
| `GET/POST/PUT /v1/admin/{roadmaps\|simulations\|missions\|rubrics}...`, `POST .../submit-review`, `POST .../publish` | admin | CMS. Publish creates an immutable version |
| `GET /v1/admin/reports`, `POST /v1/admin/reports/{id}/resolve` | admin | Audited |
| `GET /v1/admin/flags`, `PUT /v1/admin/flags/{key}` | admin | Audited, two-person rule for `ops` flags (enforced later) |
| `GET /healthz`, `GET /readyz` | internal | Liveness and readiness. Not under `/v1` |

## 5. Selected payloads

**`POST /v1/bookings`** (idem)

```json
// request
{ "mentorId": "018f...", "start": "2027-01-12T15:00:00Z", "minutes": 45,
  "kind": "roadmap_review", "intake": { "goal": "Choose between backend and devops" } }
// 201
{ "id": "018f...", "state": "confirmed", "mentorId": "018f...", "start": "2027-01-12T15:00:00Z",
  "end": "2027-01-12T15:45:00Z", "meetingUrl": null }
```

`meetingUrl` is filled asynchronously by the worker. Clients receive it through the sync feed.

**`PUT /v1/me/roadmaps/{id}/topics/{topicId}`** (etag)

```json
// headers: If-Match: "3"
{ "status": "done" }
// 200, ETag: "4"
{ "topicId": "018f...", "status": "done", "version": 4, "updatedAt": "2027-01-10T10:00:00Z" }
```

**`POST /v1/simulation-runs/{runId}/steps`**

```json
{ "stepKey": "01HZ-step-3", "decision": { "optionId": "check-logs-first" } }
// 200
{ "next": { "stepKey": "step-4", "title": "...", "artifacts": [ { "type": "log", "content": "..." } ] }, "done": false }
```

**`POST /v1/submissions`** (idem)

```json
{ "missionId": "018f...", "summary": "Built the API with pagination and caching",
  "repoUrl": "https://github.com/user/repo", "commitSha": "9fceb02...",
  "artifacts": [ { "uploadId": "018f...", "deliverableKey": "demo" } ] }
// 201
{ "id": "018f...", "state": "submitted", "attempt": 1 }
```

**`POST /v1/submissions/{id}/reviews`** (idem)

```json
{ "rubricId": "018f...", "verdict": "verified",
  "scores": { "design": 3, "debugging": 2, "communication": 3 },
  "feedback": "Clear tradeoffs. Add pagination tests." }
// 201
{ "id": "018f...", "submissionState": "verified", "evidenceCreated": 2 }
```

**`GET /v1/me/skills`**

```json
{ "items": [ { "skillId": "018f...", "name": "API Design", "level": 3, "confidence": "medium",
               "evidenceCount": 2, "lastEvidenceAt": "2027-01-09T12:00:00Z" } ] }
```

**`GET /v1/sync?since=812`**

```json
{ "cursor": 819, "hasMore": false,
  "changes": [ { "seq": 813, "entity": "notification", "id": "018f...", "op": "upsert", "version": 1 },
               { "seq": 814, "entity": "booking", "id": "018f...", "op": "upsert", "version": 2 } ] }
```

## 6. WebSocket protocol (`ws` binary)

Connect: `wss://ws.<domain>/v1?ticket=<ticket>`. Single-use ticket. JSON text frames. Max frame 4 KB.

Envelope: `{ "t": "<type>", "id": "<uuid>", "seq": 123, "ch": "room:<id>", "d": { ... } }`.

| Direction | `t` | Meaning |
| --- | --- | --- |
| client to server | `sub`, `unsub` | `{ch, lastSeq?}` subscribe or leave a channel. Server re-checks membership |
| client to server | `msg` | `{ch, kind: chat\|goal\|checkin, body, clientId}`. Deduplicated by `clientId` |
| client to server | `ack` | `{ch, seq}` |
| client to server | `ping` | Heartbeat every 25 s |
| server to client | `event` | Delivered message or state change with `seq` (monotonic per channel) |
| server to client | `presence` | `{ch, joined[], left[]}`, debounced |
| server to client | `timer` | `{sessionId, state, startedAt, durationSec, serverNow}` |
| server to client | `resync` | Client missed too much, reload over REST |
| server to client | `reconnect` | Server draining, reconnect after `delayMs` (jittered) |
| server to client | `error` | `{code, message}`, for example `rate_limited` |

Channels: `user:{id}` (notifications, sync hints) and `room:{id}`. Limits: 10 messages per second per connection (burst 20), 5 connections per user, 50 members per room. Slow consumers are disconnected with `resync`.

## 7. OpenAPI authoring rules

- Start with one `api/openapi.yaml` and shared schemas (`Problem`, `Page`, ids) in the same file or `api/common.yaml`. If it grows beyond about 3,000 lines, split per module under `api/modules/` and bundle with a dev-only tool (record the choice in an ADR first).
- Every operation has `operationId`, `summary`, security, all error responses (reference shared problem responses), and examples.
- Use `format: uuid`, `format: date-time`, explicit `maxLength`, `minimum`, `maximum`, `enum` on inputs. These drive validation.
- Run a breaking-change check (`oasdiff`) in CI against the main branch.
