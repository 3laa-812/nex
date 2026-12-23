# 05 — Domain Rules

Business rules, state machines and scoring formulas per module. These are the rules unit tests are written from. Values marked **[ASSUMPTION]** are initial and live in a `rules.go` file per module (one place, named constants, covered by table tests). They change by editing that file, never by scattering literals.

## 1. Global rules

- All times are stored and compared in UTC. A student's `timezone` is used only to decide local days (streaks) and to render time.
- Authored content (`name`, `title`, `description`) is bilingual `{ar, en}`. At least one language is required, and the API falls back to the other.
- A user may hold several roles. Role checks are done in the use case through a `Policy`, never by trusting client-supplied roles.
- Anything that moves between states uses a transition table in the domain and a guarded `UPDATE` in SQL.
- Every state change that other modules depend on appends an outbox event in the same transaction.

## 2. identity

- **Handle:** 3 to 30 characters, lowercase letters, digits and hyphens, no leading or trailing hyphen, unique (case-insensitive), not in the reserved list (`admin`, `api`, `nex`, `support`, `me`, `profiles`, and similar). Changeable at most once every 30 days **[ASSUMPTION]**.
- **Mentor application:** states `submitted` → `approved` or `rejected`. Approval sets `mentor_profiles.status = approved`, grants the `mentor` role and emits `mentor.approved`. Rejection requires a reason. Only `admin` may decide and every decision is audited.
- **Mentor kinds:** `academic_assistant`, `academic_doctor`, `academic_top_student`, `career`. Career mentors require `level` (`mid` or `senior`) and `years_experience`. Academic mentors require at least one linked course or topic in their application payload.
- **Verification levels:** `email` (default), `university` (verified university email), `professional` (verified by admin). Only displayed and filtered on, no behavioural difference in MVP.
- **Suspended users** cannot log in, book, join rooms or submit. Their public profile returns 404.
- **Account deletion:** status `deleted` immediately, tokens revoked, public profile removed. After 30 days **[ASSUMPTION]** a purge event is emitted and each module erases its data (see `06-events-and-jobs.md`).

## 3. catalog

### Roadmap lifecycle

```
draft --submit--> review --publish--> published --edit--> draft (new working copy) 
                     \--reject--> draft
published --archive--> archived
```

- Only `admin` (and later content editors) can create, edit, submit and publish.
- **Publish preconditions:** every stage has at least one topic, every topic has a title, an outcome and `est_minutes`, every topic has at least one linked skill, `reviewed_by` is set to a user with the `mentor` role and a Published mentor profile, links are checked (job `catalog.links.check`, warnings do not block).
- Publish writes an immutable snapshot to `roadmap_versions`, increments `current_version`, sets `review_expires_at` to publish time plus 6 months **[ASSUMPTION]**, emits `roadmap.published`. Topic ids are stable across versions.
- Clients always read the published snapshot, never the working tables.
- A student started on version N keeps progress by topic id when version N+1 is published. The app reports `newVersionAvailable` but does not migrate automatically.
- Roadmaps past `review_expires_at` stay visible and are flagged to admins for re-review.

### Rubrics

- A rubric has `criteria`: `[{key, label, skillId, weight (1..5), levels: [{score: 0..3, description}]}]`. A rubric is published only if every criterion has all four score descriptions.
- A mission references exactly one published rubric. Rubric versions are immutable once published, and a review stores the rubric id it used.

### Skills and roles

- `role_skills.required_level` is 1 (aware) to 4 (expert). `weight` is the importance for the role. A role needs at least 3 skills to be used in gap reports.

## 4. learning

### Topic progress

- Statuses `todo`, `doing`, `done`. Any transition between statuses is allowed (a student can reopen a topic).
- Updates are optimistic: `If-Match` version, `412 version_conflict` on mismatch. Offline replays that carry an old base version are merged by **latest server receipt wins** for status, and notes are append-only so they never conflict.
- Roadmap progress percentage = done topics divided by total topics of the started roadmap version. It is informational. The Proof Profile never shows it.
- Setting a topic to `done` records an activity of kind `topic_done`.

### Roadmap Advisor (rules-based v1)

Inputs: study year, goal, weekly hours, track interests, the latest Career Fit Report (if any), and self-rated level (`beginner`, `some`, `intermediate`). Each published roadmap has `advisor_meta`: `{levels: [...], goals: [...], weeklyHoursMin, weeklyHoursIdeal}`.

Score per candidate roadmap (sum, max 100) **[ASSUMPTION]**:

| Component | Points | Rule |
| --- | --- | --- |
| Track match | 35 | Full if the roadmap's track is in `track_interest`, 20 if it is the top track in the Career Fit Report, else 0 |
| Level fit | 25 | Full if self level is in `advisor_meta.levels`, half if adjacent |
| Goal fit | 15 | Full if goal in `advisor_meta.goals` |
| Time fit | 15 | Full if `weekly_hours >= weeklyHoursIdeal`, proportional down to 0 at `weeklyHoursMin` |
| Fit signals | 10 | Up to 10 from the average enjoyment of the student's simulation runs in this track |

Return the top 3 with score above 40, each with `reasons[]` (the components that scored, in plain language, localised). If none pass, return the top 1 with a note. The function is pure and table-tested.

### Activity days and streaks

- **Qualifying activities:** `topic_done`, `simulation_completed`, `submission_created`, `process_log_entry` (at most one counts per day), `room_session_attended` (at least 10 minutes), `action_item_done`, `session_attended`.
- A local day (in the student's timezone) is active when at least one qualifying activity exists. Recording an activity is an upsert into `activity_days` with the kind added.
- **Streak** = consecutive active local days ending today or yesterday. If neither today nor yesterday is active, the streak is 0.
- **Freezes:** a student holds up to 2 freezes **[ASSUMPTION]**, refilled to 2 on the first day of each month. A missed single day consumes a freeze automatically and the streak continues. Two consecutive missed days break it regardless of freezes.
- The streak projection is recomputed from `activity_days` by the consumer and by the hourly rollover job for students whose local day just changed.

### Gap report

For a target role, for each `role_skills` row, using the student's skill state (`effective level` and `confidence`, from the evidence summary):

| Status | Condition |
| --- | --- |
| `proven` | `level >= required_level` and `confidence in (medium, high)` |
| `unproven` | Some evidence exists but level is below required, or confidence is low |
| `missing` | No evidence at all |

Order items by `weight x (required_level - level_or_0)` descending. Each item lists recommended next steps: up to 2 roadmap topics linked to the skill and up to 2 published missions for the skill whose difficulty is at most `current level + 1`. The report is a projection rebuilt when `evidence.added`, `skill_confidence.updated` or `roadmap.published` affect the student, and recomputed fully on demand by an admin job.

## 5. sim

- A student may have one `in_progress` run per simulation. Starting again abandons the previous run.
- Steps are idempotent by `step_key`. A step must belong to the simulation script and be reachable from the previous decision. The server holds the answer logic, and the client never sees the script's scoring.
- `complete` is allowed only when the run reached a terminal step of the script. `abandoned` after 7 days of inactivity (job).
- **Reflection:** one per run, required for the run to count toward the Career Fit Report.
- **Career Fit Report** (rules-based v1), built when the student has at least 3 completed runs with reflections **[ASSUMPTION]**:
  - For each track with at least 1 completed run: `fit = avg(enjoyed) - 0.5 x avg(stress) + 0.5 x repeat_ratio x 5` (repeat_ratio is the share of runs marked repeat, so the last term is between 0 and 2.5).
  - Also per situation type (debugging, incident, code review, ...) the average enjoyment and stress.
  - Output: ranked tracks with their score, the situations the student liked and found stressful, and the number of runs the result is based on. The text always says it is a suggestion based on N experiences.
  - It is recomputed after every completed run and emits `career_fit.updated`.

## 6. mission

### Enrollment and teams

- An individual mission: one enrollment per student per mission. A team mission: the student creates or joins one team, and has at most one team per mission. Team size is between `team_min` and `team_max`, claimed with a guarded counter. A team can submit only when `member_count >= team_min`.
- Leaving a team before submission frees the seat. After submission the roster is frozen.

### Submission lifecycle

```
draft --submit--> submitted --assign--> in_review --review: verified--> verified
                                            \--review: needs_revision--> needs_revision --resubmit--> submitted
```

- Only the owner (or any team member for team missions) can submit. All required deliverables must be present. Repository URLs must be on the allowlist (`github.com`, `gitlab.com`, `bitbucket.org`) and a `commit_sha` of 7 to 40 hex characters is required when a repo is a deliverable.
- On submit the worker snapshots the repository at `commit_sha` into storage (`snapshot_key`). Reviewers see the snapshot, so later pushes cannot change what was reviewed.
- Resubmit is allowed only from `needs_revision`, at most 3 attempts **[ASSUMPTION]**, and increments `attempt`.
- **Process log:** append-only entries (`decision`, `attempt`, `blocker`, `note`, `tradeoff`) with a `client_id` for idempotency. Allowed from enrollment until the submission is `verified`. Entries cannot be edited or deleted. The log is shown to reviewers next to the deliverables.
- Uploads: allowed types and sizes (25 MB per file, 100 MB per submission **[ASSUMPTION]**), content type checked by magic bytes, scan must pass. A submission can only reference `available` media owned by the submitter or the team.

## 7. verify

### Reviewer assignment (consumer of `submission.created`)

1. Candidates are reviewers with `active = true`, whose `skill_ids` overlap the mission's skills (any reviewer if none declared), who are not the submitter or a team member, and who have no conflict of interest.
2. **Conflict of interest:** same team, same mentor-student booking in the last 30 days, or already reviewed this student's previous attempt for the same mission (to keep a second opinion) **[ASSUMPTION]**.
3. Order by lowest `assigned / max_reviews` this week, then earliest last assignment.
4. For the chosen reviewer, claim capacity with the guarded update. If no row updates, take the next candidate. If none remain, keep the submission `submitted`, raise `review.unassigned` and retry in 5 minutes.
5. Insert the assignment with `due_at = now + 5 days` **[ASSUMPTION]**, set the submission `in_review`, emit `review.assigned`.
6. An unfinished assignment past `due_at` becomes `expired`, capacity is released and the submission is reassigned.
7. **Peer review (when no mentor reviewer is available):** requires 2 distinct peers who have a verified evidence item for at least one of the mission's skills at level 2 or more. Peer evidence has the lowest weight.

### Review rules

- One review per reviewer per submission (database unique). The review must use the mission's rubric and score every criterion from 0 to 3.
- **Verdict computation** (the server computes it, the reviewer's `verdict` is validated against it): weighted average `A = sum(weight x score) / sum(weight)`. `verified` requires `A >= 2.0` and no criterion with weight >= 4 scoring 0 **[ASSUMPTION]**. Otherwise `needs_revision`.
- A mentor review is final with one reviewer. A peer verdict needs both peers to agree, and if they disagree a mentor review is requested.
- Feedback text is required for `needs_revision`.
- A review is immutable after creation. A student may request re-review once per attempt (P1).

### Evidence creation (in the same transaction as the review)

For each skill that appears in the rubric criteria, compute that skill's weighted average `A_s` from its criteria. If `A_s >= 2.0`, append an `evidence_item` for the submission's student (and for each team member with at least one process-log entry or credited contribution):

| `A_s` | Level |
| --- | --- |
| 2.0 to under 2.4 | 1 |
| 2.4 to under 2.7 | 2 |
| 2.7 to under 2.9 | 3 |
| 2.9 or more | 4 |

The level is capped by mission difficulty: difficulty 1 gives at most level 2, difficulty 2 at most level 3, difficulty 3 at most level 4 **[ASSUMPTION]**. `kind` follows the reviewer kind (`mentor_review`, `peer_review`, `company_review`). `content_hash` is a SHA-256 over the canonical review payload and the submission snapshot hash.

## 8. evidence

### Skill confidence

For a student and a skill, over their evidence items (excluding items superseded by a later correction):

```
weight(kind): live_defense 4, company_review 4, mentor_review 3, practical_task 2, peer_review 1
decay(age):   up to 12 months 1.0 | up to 24 months 0.5 | older 0.25
points            = sum( weight(kind) x decay(age) )
distinct_reviewers = count of distinct reviewer_id among items with decay >= 0.5
effective_level   = max(level) among items with decay >= 0.5, else max(level) - 1 (minimum 1)

confidence =
  high   if points >= 6 and distinct_reviewers >= 2
  medium if points >= 3
  low    otherwise
peer-only evidence is capped at low.
```

| Example evidence | Points | Reviewers | Confidence |
| --- | --- | --- | --- |
| One mentor review, recent | 3 | 1 | medium |
| Two mentor reviews, different mentors, recent | 6 | 2 | high |
| Two mentor reviews, same mentor | 6 | 1 | medium |
| One mentor review 18 months old | 1.5 | 0 (decayed) | low |
| Three peer reviews | 3 | 3 | low (peer-only cap) |
| Live defense plus mentor review | 7 | 2 | high |

- Recomputation is a **pure function** of the evidence set, serialised per `(student, skill)` with `pg_advisory_xact_lock`, and it writes only when its `computed_at` is newer than the stored row. Triggered by `evidence.added` and by the nightly decay job.
- Changing weights, thresholds or decay is a code change followed by a replay of all students. Evidence is never rewritten.

### Proof Profile

- Visibility: `private` (default), `link` (reachable by handle but not listed), `public`. The student may hide individual skills. A profile with no verified evidence shows a clear empty state.
- A public profile shows skills with level, confidence, evidence count, last evidence date, and reviewer type (mentor or company), never reviewer names without consent and never raw feedback text.
- The response is cacheable at the CDN and purged when `evidence.added` or `profile_settings` change.

## 9. mentoring

### Availability and slots

- Rules are weekly windows in the mentor's timezone with a slot length (30, 45 or 60 minutes). Time off blocks ranges.
- Free slots for a window = rules expanded in the mentor's timezone, minus time off, minus bookings in `held` or `confirmed`, minus slots earlier than now plus the minimum notice. Computed in Go (`domain.Availability`), cached 30 s per mentor.
- Constants **[ASSUMPTION]**: minimum notice 2 hours, maximum horizon 60 days, hold TTL 10 minutes (used for paid sessions later, free sessions confirm immediately), default weekly cap per mentor 5 sessions.

### Booking rules

- Only an `approved` mentor can be booked. A user cannot book themselves.
- The requested range must fit entirely inside an active availability rule window and outside time off. Overlaps with the mentor's or the student's own `held` or `confirmed` bookings are rejected by the exclusion constraints.
- The mentor's weekly cap is checked inside the booking transaction after locking the mentor's profile row (`SELECT ... FOR UPDATE`), counting confirmed and held bookings in that ISO week.
- The use case first flips overlapping expired holds to `expired`, then inserts. `23P01` maps to `slot_taken`.
- On confirmation a **pre-session brief** is built for the mentor: student goal and intake, active roadmap progress, last 3 topic notes, open action items, latest gap summary, last session summary with this mentor. It is stored in `bookings.brief`.

### State machine

```
held --> confirmed | expired | cancelled
confirmed --> completed | cancelled | no_show
```

- `cancel`: by either side. Free until 24 hours before the start **[ASSUMPTION]**. Later cancellations are allowed and recorded as late (affects reliability metrics, not blocked).
- `complete` and `no_show`: only the mentor, only after the start time. `no_show` by a student is recorded against the student, a mentor no-show is reported by the student and recorded.
- Session notes: mentor summary and student notes (etag). Action items: created by the mentor during or after the session (title, optional due date, optional topic), marked done by the student. Completing an item records an activity for the student and emits `action_item.completed`.
- Feedback: rating 1 to 5 from both sides after completion. The mentor's average rating and count are projected into search documents.

## 10. rooms

- Kinds: `focus` (quiet, goals and timer), `study` (discussion), `mission` (tied to a mission and team), `mock_interview` (pairs). Capacity 2 to 50.
- Visibility: `public` (listed) or `invite` (invite code required). The creator becomes `host`. The host can mute, remove a member, close the room, schedule sessions and start or end a session.
- **Join** is atomic: insert membership, then guarded counter update. If the room is full, roll back and return `room_full`. Leaving frees the seat. A user may be in at most 3 open rooms at once; closed rooms do not count **[ASSUMPTION]**. A nightly job reconciles `member_count` against real rows.
- **Messages:** kinds `chat`, `goal`, `checkin`, `system`. Max 2,000 characters for chat, plain text (rendered escaped), rate limited. Each message gets the next per-room `seq` inside the insert transaction, and a duplicate `client_id` within the last hour returns the original message. Retention 30 days.
- **Sessions:** the server holds `started_at` and `duration`. State `scheduled` → `running` → `ended` (or `cancelled`). Each member writes a goal at the start and marks it achieved or not at the end. Attending at least 10 minutes records a `room_session_attended` activity.
- A removed or muted user cannot send messages in that room. A report of a message or user goes to the admin queue.
- Presence: Redis key per user and room with 60 s TTL, refreshed by heartbeats every 25 s.

## 11. notify

| Notification type | Trigger | Channels (default) | Dedupe key |
| --- | --- | --- | --- |
| `booking.confirmed` | `booking.confirmed` | inapp, push, email | booking id |
| `booking.reminder.24h`, `booking.reminder.1h` | Scheduled job | inapp, push | booking id and offset |
| `booking.cancelled` | `booking.cancelled` | inapp, push, email | booking id |
| `action_item.created`, `action_item.due` | Event, scheduled job | inapp, push | action item id |
| `review.assigned` | `review.assigned` | inapp, push, email | assignment id |
| `verification.completed` | `verification.completed` | inapp, push, email | review id |
| `mentor.approved` | `mentor.approved` | inapp, email | user id |
| `streak.at_risk` | Scheduled job, evening local time | push (off by default) | student and day |
| `room.session.starting` | Scheduled job, 10 minutes before | inapp, push | session id |

- Every notification writes the inbox row and the `sync_log` entry first (source of truth), then delivery is best effort. If the user has an active WebSocket on any device, deliver there and delay push by 10 s, cancelling it if acknowledged.
- Preferences per type and channel, plus quiet hours (default none). Quiet hours defer push and email, never the inbox row.
- Emails always include an unsubscribe path. Push payloads carry only an id.

## 12. search (v1)

- Text normalisation (same function at index time and query time): lowercase Latin, strip Arabic diacritics and tatweel, unify `ا أ إ آ`, unify `ى` and `ي`, unify `ة` and `ه` only for matching, collapse whitespace.
- Mentors are searchable only when `status = approved`. Documents are updated from events using `doc_version` (older versions never overwrite newer).
- Ranking v1: text rank (`ts_rank`) plus trigram similarity on the name, then boosts for rating, soonest availability and language match. Filters (track, language, kind) are exact.

## 13. admin and audit

- Every admin action (approve or reject mentor, publish content, resolve report, change flag, suspend user) writes an `audit_log` row with actor, action, target and metadata, in the same transaction.
- Reports follow `open` → `reviewing` → `actioned` or `dismissed`. Actioning may suspend a user or close a room.

## 14. Tunable values (single source)

| Constant | Value | Where |
| --- | --- | --- |
| Handle change cooldown | 30 days | `identity/domain/rules.go` |
| Roadmap review validity | 6 months | `catalog/domain/rules.go` |
| Streak freezes per month | 2 | `learning/domain/rules.go` |
| Minimum runs for Career Fit | 3 | `sim/domain/rules.go` |
| Maximum submission attempts | 3 | `mission/domain/rules.go` |
| Upload limits | 25 MB file, 100 MB submission | `mission/domain/rules.go` |
| Review due time | 5 days | `verify/domain/rules.go` |
| Verified threshold, weighted average | 2.0 on a 0 to 3 scale | `verify/domain/rules.go` |
| Evidence weights and decay | Section 8 | `evidence/domain/rules.go` |
| Minimum notice, horizon, hold TTL | 2 h, 60 days, 10 min | `mentoring/domain/rules.go` |
| Free cancellation window | 24 h | `mentoring/domain/rules.go` |
| Weekly cap default | 5 sessions | `mentoring/domain/rules.go` |
| Rooms per user | 3 | `rooms/domain/rules.go` |
| Room chat retention | 30 days | `platform` retention job |
