# 06 — Events and Jobs

How modules talk asynchronously, and the scheduled work. Aligned with the system design section 15.

## 1. Principles

- State and its event are written **in one transaction** (transactional outbox). Producers never publish to a broker directly.
- Delivery is **at-least-once**. Every consumer is **idempotent** and **order-tolerant**.
- Events carry ids and small facts. A consumer needing more reads through the producer's public port, never the producer's tables.
- Events are a public contract: versioned JSON Schema, additive changes only.
- **Same-transaction collaboration is the exception, not the rule.** Exactly two cross-module calls share the caller's transaction, both in the review flow (see ADR-0012): `verify` calls `mission.MarkReviewed(tx)` and `evidence.Record(tx)`. Everything else is asynchronous.

## 2. Envelope

```json
{
  "id": "018f6d2e-...",                 // event id (UUIDv7), also the broker dedupe id
  "type": "booking.confirmed",
  "version": 1,                           // schema version of this type
  "occurredAt": "2027-01-10T10:00:00Z",
  "aggregate": "booking",
  "aggregateId": "018f...",
  "aggVersion": 3,                        // aggregate version, consumers ignore anything older than what they applied
  "data": { }
}
```

- Types are `module.noun.verb` in lower case with dots (`booking.confirmed`, `submission.state.changed`).
- Schemas live in `events/schemas/<type>.v<version>.json`. CI validates every produced payload in tests against its schema, and fails on a breaking change (removed field, type change, new required field).
- Go constructors for events live in the producing module's `app/events.go` (`events.BookingConfirmed(b, now)`), so a payload is built in one place.

## 3. Outbox mechanics (MVP, no broker)

**Append** (inside the use case's transaction):

```go
type Appender interface {
	Append(ctx context.Context, tx db.Tx, e Event) error // inserts into platform.outbox
}
```

**Relay** (`worker`, one loop per instance, safe to run many):

1. In a transaction: `SELECT ... FROM platform.outbox WHERE published_at IS NULL ORDER BY id LIMIT 500 FOR UPDATE SKIP LOCKED`.
2. For each row, look up the **subscription registry** (event type to consumer names) and insert one River job per consumer with `InsertTx` in the same transaction. Job args carry `event_id`, `type`, `aggregate_id`, `agg_version`, and `data`.
3. `UPDATE platform.outbox SET published_at = now() WHERE id = ANY($1)`. Commit.
4. Poll every 500 ms, or wake immediately on `LISTEN/NOTIFY` raised by the append. Run up to 4 relays in parallel.

A crash between steps leaves the transaction uncommitted, so the rows are claimed again. Jobs are idempotent, so a replay is harmless.

**Later (growth):** step 2 publishes to NATS JetStream with the event id as the message id (the broker deduplicates), and consumers move one at a time. Producers do not change.

**Subscription registry:** `internal/platform/events/registry.go` maps event types to consumers. Each module registers its consumers in `module.go`. A missing consumer for a listed event fails a startup test.

## 4. River setup

| Queue | Purpose | Workers (default, per instance) |
| --- | --- | --- |
| `critical` | Auth emails, review assignment, notification inbox writes | 10 |
| `default` | Most consumers | 20 |
| `bulk` | Digests, reindex, recompute sweeps, snapshots, scans | 4 |

- Retry policy: exponential backoff with jitter, max 8 attempts for consumers, 5 for external calls (email, push, meeting links). After the final failure the job is `discarded` and an alert fires. A discarded-jobs dashboard and a `replay` command exist.
- Use `UniqueOpts` (by args and period) for jobs that must not duplicate (reminders, digests, rollovers).
- Enqueue inside a transaction with `client.InsertTx` whenever the job must exist if and only if the data change commits.
- Job workers receive a logger, a transaction runner and their module's ports. They obey context cancellation and a per-job timeout (default 60 s, bulk 10 min).
- River's own migrations are applied by `cmd/migrate` after module migrations.

## 5. Consumer registry (MVP)

Idempotency strategies: **natural** (upsert, recompute, `ON CONFLICT DO NOTHING`), **processed** (`platform.processed_events` row inserted in the same transaction as the effect), **unique** (a unique key on the target).

| Consumer | Module | Event | Action | Idempotency | Ordering key |
| --- | --- | --- | --- | --- | --- |
| `notify.inbox` | notify | most events (see 05 section 11) | Build notification intents, write inbox row and sync_log, schedule delivery jobs | unique (dedupe key) | user id |
| `notify.deliver` | notify | internal job | Deliver by WebSocket, web push, email | natural (delivery log) | none |
| `verify.assign` | verify | `submission.created` | Pick reviewer, claim capacity, create assignment | unique (submission, reviewer) | submission id |
| `learning.activity` | learning | `submission.created`, `simulation.run.completed`, `room.session.ended`, `action_item.completed`, `booking.completed` | Record activity day, recompute streak | natural | student id |
| `learning.skillstate` | learning | `skill_confidence.updated` | Upsert local skill state | natural (version check) | student id |
| `learning.gap` | learning | `evidence.added`, `roadmap.published` | Rebuild gap reports for affected students and roles | natural | student id |
| `evidence.confidence` | evidence | `evidence.added` (own) | Recompute confidence for affected skills, emit `skill_confidence.updated` | natural, advisory lock per student and skill | student id |
| `mission.progress` | mission | `verification.completed` | Notification hints and mission enrollment state only (submission state is set in the review transaction) | natural | submission id |
| `search.mentors` | search | `mentor.approved`, `profile.updated`, `booking.completed` | Upsert mentor doc (rating, availability hint) | natural (doc_version) | mentor id |
| `search.content` | search | `roadmap.published`, `mission.published`, `room.created` | Upsert doc | natural (doc_version) | document id |
| `mentoring.meeting` | mentoring | `booking.confirmed` (own) | Create meeting link via provider adapter, update booking, emit sync change | processed | booking id |
| `media.process` | platform | `upload.completed` | Sniff type, scan, strip metadata, thumbnails, mark `available` | natural | media id |
| `mission.snapshot` | mission | `submission.created` (own) | Fetch repo at commit SHA into storage | natural (skip if `snapshot_key` set) | submission id |
| `cache.invalidate` | platform | `mentor.approved`, `profile.updated`, `roadmap.published`, `evidence.added` | Delete or version Redis keys, purge CDN path | natural | none |
| `erase.user` | each module | `user.purge` | Erase or anonymise that module's data | natural | user id |

## 6. Event catalog

| Event | Producer | Key `data` fields |
| --- | --- | --- |
| `user.registered` | identity | `userId`, `locale` |
| `mentor.application.submitted` | identity | `applicationId`, `userId` |
| `mentor.approved` | identity | `userId` |
| `profile.updated` | identity | `userId`, `kind` (student, mentor) |
| `user.purge` | identity | `userId` |
| `roadmap.published` | catalog | `roadmapId`, `version`, `trackId` |
| `rubric.published` | catalog | `rubricId` |
| `roadmap.started` | learning | `studentId`, `roadmapId`, `version` |
| `topic.status.changed` | learning | `studentId`, `roadmapId`, `topicId`, `status` |
| `streak.updated` | learning | `studentId`, `current`, `longest` |
| `simulation.run.completed` | sim | `runId`, `studentId`, `simulationId` |
| `career_fit.updated` | sim | `studentId`, `basedOnRuns` |
| `mission.enrolled` | mission | `missionId`, `studentId`, `teamId` |
| `mission.published` | mission | `missionId`, `version` |
| `submission.created` | mission | `submissionId`, `missionId`, `submittedBy`, `teamId`, `attempt` |
| `submission.state.changed` | mission | `submissionId`, `state` |
| `upload.completed` | platform | `mediaId`, `ownerId` |
| `review.assigned` | verify | `assignmentId`, `submissionId`, `reviewerId`, `dueAt` |
| `review.unassigned` | verify | `submissionId` |
| `verification.completed` | verify | `reviewId`, `submissionId`, `verdict`, `studentIds[]` |
| `evidence.added` | evidence | `studentId`, `skillIds[]`, `evidenceIds[]` |
| `skill_confidence.updated` | evidence | `studentId`, `skillId`, `level`, `confidence` |
| `booking.held` / `booking.confirmed` | mentoring | `bookingId`, `mentorId`, `studentId`, `start`, `end` |
| `booking.cancelled` | mentoring | `bookingId`, `cancelledBy`, `late` |
| `booking.completed` / `booking.no_show` | mentoring | `bookingId`, `mentorId`, `studentId` |
| `action_item.created` / `action_item.completed` | mentoring | `actionItemId`, `bookingId`, `studentId`, `topicId` |
| `room.created` | rooms | `roomId`, `kind` |
| `room.session.ended` | rooms | `sessionId`, `roomId`, `attendees[{userId, minutes}]` |
| `report.created` / `report.resolved` | admin | `reportId`, `targetType`, `targetId` |

## 7. Consumer pattern

```go
// processed-style idempotency, inside the same transaction as the effect
func (c *MeetingConsumer) Work(ctx context.Context, job *river.Job[MeetingArgs]) error {
	return c.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		first, err := c.processed.Mark(ctx, tx, "mentoring.meeting", job.Args.EventID) // INSERT ... ON CONFLICT DO NOTHING
		if err != nil || !first {
			return err // already handled, or failed: let River retry
		}
		return c.svc.AttachMeetingLink(ctx, tx, job.Args.BookingID)
	})
}
```

Order tolerance: compare `aggVersion` with the stored version and skip older events. For projections, recompute from the source of truth rather than applying deltas.

## 8. Scheduled jobs

| Job | Schedule | Queue | Description |
| --- | --- | --- | --- |
| `platform.outbox.relay` | continuous | critical | Section 3 |
| `platform.partitions.ensure` | daily 02:00 | bulk | Create future partitions, alert if default partitions hold rows |
| `platform.cleanup.idempotency` | hourly | bulk | Delete keys older than 48 h in batches of 5,000 |
| `platform.cleanup.outbox` | daily | bulk | Drop outbox partitions older than 7 days |
| `platform.cleanup.processed` | daily | bulk | Delete `processed_events` older than 14 days |
| `platform.media.sweep` | hourly | bulk | Delete `pending` uploads older than 24 h |
| `mentoring.holds.expire` | every minute | default | Flip expired holds to `expired` |
| `mentoring.reminders` | every 5 minutes | default | Enqueue 24 h and 1 h reminders (unique per booking and offset) |
| `mentoring.noshow.sweep` | hourly | default | Flag confirmed bookings past their end without completion for mentor action |
| `verify.assign.sweep` | every 5 minutes | default | Retry unassigned submissions, expire overdue assignments |
| `verify.capacity.rollover` | weekly Monday 00:05 | bulk | Create next week's capacity rows from reviewers' weekly caps |
| `learning.streak.rollover` | hourly | bulk | Recompute streaks for students whose local day just changed |
| `learning.gap.rebuild` | on demand, admin | bulk | Rebuild all gap reports (used after rule changes) |
| `evidence.confidence.decay` | nightly 03:00 | bulk | Recompute confidence for students with evidence crossing a decay boundary, in keyset chunks of 1,000 |
| `evidence.confidence.rebuild` | on demand, admin | bulk | Replay all evidence to rebuild `skill_confidence` |
| `rooms.counter.reconcile` | nightly | bulk | Repair `member_count` drift |
| `rooms.sessions.reminders` | every minute | default | Notify 10 minutes before a scheduled session |
| `rooms.sessions.autoend` | every minute | default | End sessions past their duration |
| `sim.runs.abandon` | daily | bulk | Mark runs inactive for 7 days as abandoned |
| `catalog.review.expiry` | daily | bulk | Flag roadmaps past `review_expires_at` |
| `catalog.links.check` | weekly | bulk | Check resource links in published roadmaps |
| `notify.digest.weekly` | weekly (P1) | bulk | Not in MVP |
| `search.reconcile` | nightly | bulk | Compare document counts and rebuild drifting docs |
| `identity.purge.accounts` | daily | bulk | Emit `user.purge` for accounts past the grace period |

All batch jobs: keyset chunks with a checkpoint, a separate small DB pool, safe to re-run, and metrics for processed count and duration.

## 9. Failure and replay

- Metrics: `outbox_oldest_unpublished_seconds` (alert over 120), `river_queue_depth`, `river_job_discarded_total`, per-consumer duration and error counts.
- A discarded job can be replayed with `worker replay --job-id <id>` after the cause is fixed. Projections can be rebuilt from source data with the admin rebuild jobs.
- Poison events never block other events, because each consumer job is independent.
