# 00 — Product Context

## What NEX is

NEX moves a student from **Potential → Practice → Proof → Opportunity**. The student explores a career through simulations, sees the gap against real job requirements, does missions, gets the work verified, builds an evidence-based profile, and later receives opportunities. Mentoring, roadmaps and Study Rooms keep the student moving and are part of the same journey.

Languages: Arabic first (RTL) and English. Market: Egyptian university students first, then the Gulf. Launch tracks: software (Frontend, Backend, Mobile, Data/AI, DevOps) plus at least two other engineering tracks **[ASSUMPTION]**.

## Core loop (six steps)

1. **Explore & Simulate:** choose a field, run Career Simulations, get a Career Fit Report.
2. **Identify Gaps:** compare current evidence with a target role's required skills.
3. **Take Missions:** individual or team challenges (simulated in MVP, company-sponsored later).
4. **Get Verified:** a mentor or peer reviews the work against a rubric, judging the process not only the result.
5. **Build Proof Profile:** skills, evidence and confidence in one profile.
6. **Get Opportunities:** employers find students by verified skills (P2, not in MVP).

Supporting: academic and career **mentoring** (booking, session notes, action items), **roadmaps** (library, advisor, progress), **Rooms** (focus, study group, mission), **streaks** and accountability.

## Roles

| Role | Description |
| --- | --- |
| `student` | Default role. Learns, does missions, books mentors |
| `mentor` | Academic (TA, doctor, top student) or career (mid or senior professional). Approved by admin |
| `reviewer` | Reviews mission submissions. Usually a mentor with reviewer capacity set |
| `employer` | P2 |
| `org_admin` | University or community admin (P2) |
| `admin` | Platform staff |

A user can hold several roles (a top student can also be a mentor).

## MVP scope (FRD phase 1, all P0)

In: accounts and onboarding, student and mentor profiles with admin approval, roadmap library with review workflow and a rules-based Roadmap Advisor, progress tracking with notes, streaks, simulations and Career Fit Report, skill taxonomy and Gap Report, missions (simulated, individual and team), uploads, submissions with process log, verification by mentor or peer, append-only evidence and skill confidence, public Proof Profile, free mentor booking with action items, Rooms (text, presence, timer, goals), notifications (inbox, email, WebSocket, web push) with multi-device sync, Postgres search, admin CMS and moderation.

Out (do not build): payments and ledger, packages and subscriptions, Live Defense scheduling, Quick Match, WhatsApp, employer module, paid trials, university dashboards, Elasticsearch/OpenSearch, NATS, LiveKit video, sharding, multi-region.

## Glossary

| Term | Meaning |
| --- | --- |
| Track | A field (Backend, Frontend, Mechanical, ...) |
| Role (job role) | A target job (Junior Backend Developer) with required skills |
| Skill | A provable ability, e.g. API Design |
| Roadmap | Ordered stages and topics to learn a track or role |
| Topic | One unit in a roadmap, with an outcome |
| Simulation | A scripted work scenario (incident, code review) used to feel the work |
| Fit Signal | A student's reaction to a simulation (enjoyment, stress, repeat) |
| Mission | A practical challenge with a rubric and required deliverables |
| Submission | A student's or team's delivered work for a mission |
| Process Log | Append-only record of decisions and steps while doing a mission |
| Review | A reviewer's rubric-based assessment of a submission |
| Evidence Item | An immutable record that a skill was demonstrated, created from a review |
| Skill Confidence | High, Medium or Low, derived from evidence type, recency and reviewers |
| Gap Report | Per target role, which skills are proven, unproven or missing |
| Proof Profile | Public or link-shared view of skills, evidence and confidence |
| Booking | A mentor session reservation (held, confirmed, ...) |
| Action Item | A task agreed in a session, tied to a roadmap topic |
| Room | A shared study or work space with members, chat, goals and a timer |
| Activity Day | A day on which the student did a qualifying action (for streaks) |
| Outbox | Table of events written in the same transaction as state changes |

## Non-functional targets (summary)

Core API 99.9% monthly. Reads p95 < 200 ms, writes p95 < 400 ms. Realtime delivery p99 < 500 ms in-region. Notification inbox row < 5 s. Postgres RPO <= 5 min, RTO <= 30 min at MVP. Strong consistency for money, bookings, capacity, evidence; eventual (seconds) for search, confidence, gap reports.

## Sizing assumptions (for design decisions, not for MVP infrastructure)

Scale phase: 5M registered, 1M daily active, about 6,900 peak API QPS, 100K peak WebSocket connections, 200K submissions per day. The MVP runs at pilot scale (10K users) on one region, but code must not block the growth path: partitioned append-only tables, keyset pagination, idempotent consumers, stateless services.
