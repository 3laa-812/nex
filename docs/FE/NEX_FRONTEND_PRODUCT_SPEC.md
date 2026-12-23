# NEX: Product + Frontend Specification (per module)

**Status:** v1 draft for F1 (web MVP), written 2026-12-11.
**Companions:** `AGENT_BACKEND_PROMPT.md` (backend, B1), `AGENT_FRONTEND_PROMPT.md`
(frontend engineering rules). Those two say *how to build*. **This file says
*what each module is for, who uses it, what every screen contains, and how it
should feel and behave*.**

**Precedence when documents disagree:** OpenAPI (`api/openapi.yaml`) for any
field, path or enum → NEX Design System / `DESIGN.md` for tokens, type, copy
voice and RTL → FRD for priorities → this file. Entity field lists below are
**indicative** (they show what the screen needs), never a substitute for the
generated types. If a screen needs a field the API does not have, record it in
section 19 (gaps) and do not invent it.

**Priority tags** used below are *proposed* by this file: **P0** = needed for the
F1 end-to-end loop, **P1** = ships in F1 if time allows or right after, **P2** =
later. The FRD overrides these.

---

## 0. Product in one page

**NEX**: *your next step.* A **Career Proof Network** for Arabic-speaking
students and early-career engineers, starting in Egypt (then KSA / Gulf).

Positioning: **Potential → Practice → Proof → Opportunity.** Roadmaps and
mentoring exist everywhere; NEX's difference is that every skill carries
**evidence** (verified work, reviewed on process, not only on result) and a
**confidence level**, not a progress percentage, and the result is a public
**Proof Profile** an employer can trust more than a CV.

### The loop (every screen should make the next step obvious)

```
Explore & Simulate → Identify Gaps → Take Missions → Get Verified
        → Build Proof Profile → Get Opportunities (later)
```
Supporting parts of the same journey: **Roadmaps** (what to learn),
**Mentoring** (human guidance), **Study Rooms** (accountability with friends).

### Who pays (shapes the product, not F1 billing)
Student (a portfolio with real value) · Company (candidates with evidence) ·
University (readiness tracking). F1 is free for students; Pro, employer and
university surfaces are B2/B3 and only get *extension points* now (section 18).

### What F1 must prove
A student can go from **a simulation → a gap → a mission → a verified
review → an evidence item on a public profile**, in Arabic, on a phone, on a
bad connection. Everything else supports that.

---

## 1. Personas

| Persona | Who | Wants | Fears | Key modules |
|---|---|---|---|---|
| **Student explorer** (primary) | Engineering/CS student, year 1–3, unsure of direction | A clear "what should I do next", proof of ability beyond grades | Wasting time on the wrong path; being behind | catalog, sim, learning, rooms |
| **Student builder** (primary) | Year 3–final/fresh grad, knows the field | Real work to show, feedback on process, interviews | Empty CV; feedback from nobody | mission, verify, evidence, mentoring |
| **Career mentor** | Working engineer (mid/senior) | Efficient way to guide and give back; recognition | Time sink; unserious students | mentoring, verify |
| **Academic mentor** | TA / doctor / top student | Help students with courses, track their struggle | Scattered requests | mentoring (academic kind), learning notes |
| **Peer reviewer** | Advanced student | Reputation, learning from others' work | Reviewing badly; unclear rubric | verify |
| **Admin / content ops** | NEX team | Keep content correct, approve mentors, handle reports | Bad content, abuse | admin |
| *(later)* Employer, University | Hiring team / faculty | Evidence-based candidates / readiness data | Fake proof | B3 |

Design for the **student on a mid-range Android phone, intermittent
connection, Arabic-first** as the default, and the mentor on a laptop between
meetings as the second case.

## 2. Product principles (use these to settle any UX argument)

1. **One obvious next step.** Every screen answers "what do I do now?" with a
   single primary action (the dashboard's `NextStepCard` is the model).
2. **Evidence over progress bars.** Never show a bare percentage as proof of
   skill. Show evidence count, type, recency, reviewers and the confidence
   label the API returns.
3. **Process counts.** Surface the process log and `process_verified`; reward
   showing the work, not only the output.
4. **Honest states.** Show real status (in review, changes requested,
   appealed). Never fake progress or optimistic verification.
5. **Never lose work.** Drafts autosave; errors keep input; offline is a state,
   not a failure.
6. **Arabic is the default, not a translation.** Layouts are designed RTL-first
   and checked LTR; copy is written in Arabic, not translated word for word.
7. **Trust is visible.** Who verified, when, what type, what it superseded.
8. **Respect the student's time and privacy.** Profile visibility is opt-in
   per item, defaults conservative; no dark patterns around streaks.
9. **Calm, energetic, premium** (identity direction *Spark*: youthful and
   polished, not childish). Motion adds meaning; it never blocks.

## 3. Global experience (applies to every module)

### 3.1 App shell and navigation
- **Public shell:** header (logo, Tracks, Skills, language switch, theme,
  Sign in / Start), footer (about, contact, legal, language).
- **Authenticated shell, mobile (< lg):** top bar (logo, search icon, bell,
  avatar) + **bottom tab bar**: *Home · Learn · Missions · Rooms · More*.
  "More" holds Evidence, Mentors, Sessions, Profile, Settings, Review (if
  reviewer), Mentor (if mentor).
- **Authenticated shell, desktop (≥ lg):** left sidebar (RTL: right side) with
  the same groups, command-palette search (`/` or `Ctrl/Cmd+K`), bell, avatar.
- Role-aware items appear only when `/v1/me` roles allow (`reviewer`,
  `mentor`, `admin`); the backend remains the authority.
- Breadcrumbs only on deep content (roadmap → topic, mission → workspace).

### 3.2 Onboarding (P0, first sign-in)
Goal: reach the first meaningful action in under 3 minutes.
1. **Welcome** (one screen): value in one line + "Start".
2. **Where are you?** year of study, faculty/major, country (default Egypt) :
   chips, skippable.
3. **What interests you?** pick 1–3 tracks (from catalog) or "I'm not sure".
4. **First action** branches: *not sure* → start a short simulation;
   *chose a track* → open its roadmap + recommended first mission.
Each step is skippable, resumable, and saves to the profile so the advisor
can use it. No step may block entry to the app.

### 3.3 Universal screen states (required on every data screen)
| State | Behavior |
|---|---|
| Loading | Skeleton matching final layout (no layout shift); spinner only for button actions |
| Empty | Illustration + one sentence + one primary action ("Browse tracks") |
| Error | Plain message, retry button, `request_id` copy-reference; keep user input |
| Offline | Persistent banner; cached content stays readable; writes queue where supported (section 16.2) else disabled with reason |
| Partial | Show what loaded; failed widget shows inline retry, not a full-page error |
| Forbidden | "You don't have access" + the way back; never a redirect loop |
| Stale edit (412) | Banner "changed elsewhere" + show-my-version / take-theirs choice |

### 3.4 Copy and tone
- Voice from the Design System. Direct, warm, encouraging, never patronising.
- Arabic written natively (clear modern Arabic with friendly register);
  technical terms may stay in English inside `<bdi>` (e.g. *React*, *API*).
- No exclamation-spam. Celebrate real milestones only (first verified evidence,
  a streak milestone) with brief, skippable motion.
- Errors say what happened and what to do. Never blame the user, never show
  raw server text.
- All strings are message keys: `module.screen.element` (e.g.
  `mission.detail.enroll.cta`).

### 3.5 Motion and feedback
- Spark identity allows playful micro-motion (stickers, hand-drawn accents);
  keep it on **celebratory and empty-state** moments, not on data-dense screens.
- Durations short (150–250 ms UI, ≤ 600 ms celebration). Honor
  `prefers-reduced-motion`: replace with static or fade.
- Success pattern: inline confirmation (toast for background actions,
  inline for forms). Destructive actions: confirm dialog stating the effect.

### 3.6 Gamification (rewards and penalties): product decision needed
The founding idea is *reward and penalty mechanics to keep students on their
timeline*. The backend B1 supports only **streaks derived from activity days**.
Proposed F1 scope (**P1**):
- **Streak + activity calendar** (supported).
- **Positive reinforcement only in F1**: streak milestones, "mission on track"
  nudges, room-goal completion marks.
- **No penalties in F1.** Penalty mechanics (lost streak shaming, forfeits)
  risk demotivating the exact students NEX wants to retain. If the owner
  wants them, test with the pilot group first (section 19, decision G1).
- Streak is **forgiving by design** (e.g. a visible "rest day" concept) if the
  backend supports it; otherwise show current and best streak without
  shaming copy.

### 3.7 Settings (P0)
Account (name, handle, email), **Locale & theme**, **Notifications** (in-app,
email, push per category), **Privacy** (profile visibility, per-evidence
visibility), **Devices/sessions** (list, sign out), **Consent** (analytics),
**Danger zone** (delete account: flow defined, endpoint pending, section 19, G7).

## 4. Shared component catalog

**Primitives** (`shared/ui`): Button (primary/secondary/ghost/danger, loading),
IconButton, Input, Textarea, Select, Combobox, Checkbox, Radio, Switch, Tabs,
Dialog, Sheet/Drawer, Popover, Tooltip, Toast, Badge, Avatar(+Group), Card,
Skeleton, EmptyState, ErrorState, LoadMore, Stepper, ProgressBar, Table,
Banner, Breadcrumb, Calendar/DatePicker (locale-aware).

**Domain components** (reused across modules):

| Component | Used in | Purpose / key props |
|---|---|---|
| `NextStepCard` | home, learn | Single recommended action with reason and CTA |
| `TrackCard`, `SkillChip` | catalog, profile, gap report | Skill name (bdi), level/confidence optional |
| `ConfidenceBadge` | evidence, profile, gaps | Exhaustive map from API enum → label/icon/tone/tooltip |
| `EvidenceCard` | evidence, profile | Skill, type, date, reviewers, `process_verified`, supersedes link |
| `ProcessVerifiedMark` | evidence, profile | Distinct icon + text + explanatory tooltip |
| `RoadmapGraph` / `RoadmapList` | catalog, learn | Graph (≥ md) and list (default mobile), same data |
| `TopicStatusControl` | learn | Not started / in progress / done with ETag handling |
| `MissionCard`, `RubricView` | mission, verify | Effort, skills, verifier type; rubric criteria |
| `StatusTimeline` | submission | Submitted → in review → outcome (+ appeal) |
| `SlotPicker` | mentoring | Day strip + time chips in user's time zone |
| `RoomCard`, `MemberList`, `TimerPanel`, `ChatPanel` | rooms | Capacity, presence, shared timer, virtualized chat |
| `UploadDropzone` | mission | Presign → PUT → complete, progress, cancel, retry |
| `NotificationItem` | notify | Icon, text, time, read state, deep link |
| `ShareButton` | profile | Native share sheet or copy link |

## 5. Shared data glossary (indicative)

- **Track** → has **Roadmaps** → have **Topics** that map to **Skills**.
- **Role** (e.g. frontend engineer) = a set of required **Skills** (used by gap
  report and career fit).
- **Simulation** → **Run** → **Steps** (variable `jsonb`) → **Reflection**;
  produces **Career fit** and feeds the **Gap report**.
- **Mission** → **Enrollment** → **Submission** (+ process log, uploaded
  media) → **Review** (rubric, immutable) → **Evidence item** (append-only,
  `supersedes_id`) → **Skill confidence** (projection) → **Proof Profile**.
- **Mentor** → availability rules → **Slots** → **Booking** → **Session**
  (+ notes).
- **Room** → members (capacity), goals, timer, messages (`seq`).
- **Notification** (inbox first), **Sync** (cursor + mutations).

## 6. Analytics taxonomy (typed, consent-gated, no personal data)

Funnel events (one per loop step) plus health events. Names are
`noun_verb`, versioned in `shared/analytics/events.ts`.

| Stage | Events |
|---|---|
| Acquire | `landing_viewed`, `track_viewed`, `signin_started`, `signin_completed` |
| Onboard | `onboarding_step_completed`, `onboarding_skipped` |
| Explore | `simulation_started`, `simulation_step_completed`, `simulation_completed`, `career_fit_viewed`, `gap_report_viewed` |
| Learn | `roadmap_opened`, `topic_status_changed`, `streak_milestone_reached` |
| Practice | `mission_viewed`, `mission_enrolled`, `upload_completed`, `mission_submitted` |
| Verify | `review_claimed`, `review_submitted`, `appeal_submitted` |
| Prove | `evidence_viewed`, `profile_visibility_changed`, `profile_shared`, `profile_viewed_public` |
| Mentor | `mentor_viewed`, `slot_selected`, `booking_confirmed`, `booking_cancelled` |
| Rooms | `room_joined`, `room_left`, `room_goal_completed`, `room_message_sent` |
| Quality | `error_shown` (code only), `web_vital`, `offline_entered`, `flag_exposed` |

Rules: no emails, names, free text or tokens in properties; every property
is an enum, id or number; screen name uses the route pattern, not the URL.


---

# MODULE SPECIFICATIONS

Each module uses the same template: **Purpose · Users · User stories ·
Screens · Components · Data · States & rules · Copy (indicative) · Analytics ·
A11y / RTL · Edge cases · Acceptance criteria.**
Routes are UI routes under `/[locale]`. "Copy" strings are indicative; the
Design System voice wins.

---

## 7. Module: identity (P0)

**Purpose.** Get a person in quickly and safely, and give every other module a
trustworthy session.
**Users.** Everyone.

**User stories**
- As a visitor I sign in with just my email: no password to forget.
- As a returning user my session just works across tabs and days.
- As a user I can see and end my sessions on other devices.
- As a user I choose my language and theme and they stick.

**Screens**
| Screen | Content | Actions / rules |
|---|---|---|
| `/sign-in` | Email field, short value line, "Continue", note on how login works | Request OTP / magic link. Same message whether or not the email exists. Honor `rate_limited` with a visible countdown |
| `/verify` | 6-digit OTP boxes (one input semantically, `one-time-code`), "Open mail app" shortcut, resend with timer | Auto-submit at 6 digits; paste fills all; wrong/expired code messages by `code`; resend cooldown |
| Magic-link landing | Spinner → success redirect or "link expired, request a new one" | Single-use; error states by code |
| `/settings/profile` | Display name, handle (availability check), avatar (upload), headline | Handle rules shown inline; ETag-protected save |
| `/settings/security` | Active sessions/devices list (device, last active, current badge), "Sign out of all others" | Confirm dialog; reflects server-confirmed result |
| Sign-out | Immediate, all tabs | Broadcast; clears cookies via BFF |

**Components.** `OtpInput`, `HandleField` (debounced availability), `AvatarUploader`,
`SessionList`, `ResendTimer`.

**Data (indicative).** user {id, display_name, handle, email, locale, roles[],
avatar_url}, session {id, device_label, last_seen_at, current}.

**States & rules**
- Handle: lowercase latin letters, digits, `_`/`-`, length bounds from API;
  validation errors mapped to the field.
- OTP never logged or stored; input cleared on failure but not the email.
- Role-gated nav comes from `/v1/me`; unknown role strings ignored safely.

**Copy (indicative)**
- `identity.signin.title`: ar "ابدأ خطوتك الجاية" / en "Start your next step"
- `identity.signin.helper`: ar "هنبعتلك كود على إيميلك، من غير باسورد" / en "We'll email you a code, no password needed"
- `identity.verify.resend`: ar "ابعت الكود تاني بعد {s} ثانية" / en "Resend code in {s}s"

**Analytics.** `signin_started`, `signin_completed`, `signin_failed` (code).

**A11y / RTL.** OTP group labelled as one control; digits always LTR inside the
RTL page (`dir="ltr"` on the code field); timer announced politely at
milestones, not every second.

**Edge cases.** Code expired mid-typing; user opens link on another device
(show "continue here or request a new link"); suspended account (clear,
non-leaky message); parallel tab refresh; clock skew; email typo (offer
"change email" on verify screen).

**Acceptance.** New user signs in from phone in < 60 s; two tabs refreshing
at once never log the user out; reused refresh token signs out all tabs;
no screen leaks whether an email is registered.

---

## 8. Module: catalog (P0)

**Purpose.** Public, fast, SEO-friendly discovery of tracks, roadmaps and
skills; the top of the funnel.
**Users.** Visitors (acquisition), students (exploration).

**User stories**
- As a visitor I understand what NEX offers and see real career paths.
- As an explorer I compare tracks and see which skills a role needs.
- As a student I open a roadmap and understand the order and effort.

**Screens**
| Screen | Content | Actions |
|---|---|---|
| `/` landing | Hero (promise + CTA), the loop explained in 5 beats, featured tracks, a sample Proof Profile, trust/proof section, FAQ, final CTA | Start (sign-in), browse tracks |
| `/tracks` | Grid of tracks (name, one-line pitch, #roadmaps, level tags), filter chips (domain, level) | Open track |
| `/tracks/[slug]` | Track header, who it's for, outcomes, roadmaps list with effort estimate, skills chips, related missions/simulations teaser, CTA "Start this track" | Start (auth gate → onboarding/enroll) |
| `/roadmaps/[id]` | Roadmap title, view toggle **Graph / List**, topic nodes with state if signed in, side drawer for topic detail (summary, skills, resources, linked missions) | Open topic, add to my plan (signed in) |
| `/skills` | Searchable/filterable skill directory (by domain), skill detail drawer (what it is, roles needing it, missions that prove it) | Open mission |
| Not-found / empty filters | Friendly empty state with "clear filters" | |

**Components.** `TrackCard`, `RoadmapGraph` (keyboard-navigable; arrow keys
move between nodes; Enter opens), `RoadmapList` (accessible default on
mobile), `TopicDrawer`, `SkillGrid`, `FilterChips`, `JsonLd`.

**Data (indicative).** track {id, slug, title, summary, level, roadmap_ids,
skill_ids, version}, roadmap {id, track_id, title, topics[], estimated_hours},
topic {id, title, summary, skill_ids[], prerequisites[], resources[]}, skill
{id, name, domain}, role {id, name, skill_requirements[]}.

**States & rules**
- All public content is ISR with tags; admin changes appear after the
  revalidation webhook, never via client polling.
- Content is **versioned**; show the version badge only to admins.
- Graph never the only representation (list is always available).

**Copy.** Landing hero is the product's single most important copy: draft it
with the owner in Arabic first; keep to the Design System voice.

**Analytics.** `landing_viewed`, `track_viewed`, `roadmap_opened`,
`signin_started` (with source = landing/track CTA).

**A11y / RTL.** Graph direction follows reading order (RTL graphs flow right
→ left); node status never by color alone; JSON-LD and `hreflang` for ar/en;
OG images per track.

**Edge cases.** Track with no roadmap yet ("coming soon", with notify-me if
supported later); deleted/unpublished slug (404 with suggestions); very long
topic titles; Latin skill names inside Arabic text.

**Acceptance.** LCP ≤ 2.5 s on slow 4G for `/tracks`; roadmap usable by
keyboard only; admin edit reflected publicly within the revalidation window.

---

## 9. Module: learning (P0 core, P1 extras)

**Purpose.** Turn a roadmap into a personal, trackable plan; keep students
moving with a clear next step and a gentle streak. Includes the **mentor
follow-up note** idea: notes attached to topics so a mentor can follow up.
**Users.** Students (primary); mentors reading shared notes (P1).

**User stories**
- As a student I mark topics in progress/done and see what's next.
- As a student I add a note to a topic (what confused me, a link, a result).
- As a student I see my streak and activity honestly, without shame.
- As a student I get a recommended next step based on what I told NEX.
- (P1) As a mentor I can see the notes a student chose to share before a session.

**Screens**
| Screen | Content | Actions |
|---|---|---|
| `/home` | **NextStepCard** (advisor recommendation + reason), StreakCard, in-progress roadmap(s), active mission, upcoming session, recent evidence, room invitations | Primary CTA from NextStepCard |
| `/learn` | My tracks/roadmaps with progress summary and "continue" | Open roadmap, add roadmap |
| `/learn/roadmaps/[id]` | Same roadmap view as catalog but personal: topic status controls, per-topic note, activity calendar | Change status (optimistic + ETag), add/edit note, share note with mentor (P1) |
| Roadmap picker (modal or screen) | Choose a roadmap **or** "suggest one for me" (uses onboarding + simulation data) | Confirm, see why it was suggested |

**Components.** `NextStepCard`, `StreakCard`, `ActivityCalendar`,
`TopicStatusControl`, `TopicNoteEditor` (autosave draft), `ProgressSummary`,
`RecommendationReason` ("because you …").

**Data (indicative).** progress {roadmap_id, topic_id, status, updated_at,
version(ETag)}, activity_days[], streak {current, best} (derived from the
API), recommendation {kind, target, reason_key, params}, note {topic_id, text,
shared_with_mentor?}.

**States & rules**
- Status changes are optimistic; a 412 reverts and shows the stale-edit
  banner. Never compute streaks client-side.
- "Progress" summarizes **topic completion only** and is labelled as such. It
  never implies skill level (that is evidence + confidence).
- Recommendations must always show a short, human reason.

**Copy.** Streak: encouraging, no loss-framing: "٣ أيام متتالية، كمّل" /
"3 days in a row, keep going". Zero-state: "ابدأ بموضوع واحد النهارده".

**Analytics.** `roadmap_opened`, `topic_status_changed`,
`streak_milestone_reached`, `recommendation_clicked`.

**A11y / RTL.** Calendar navigable by keyboard with day announcements;
progress as text + bar; status control has accessible names for each state.

**Edge cases.** Roadmap content updated (new topics) after the student
started (show "new topics added" marker, never reset progress); activity from
two devices same day (idempotent); timezone near midnight (day boundary is
server-defined; UI explains if confusing); notes with RTL/LTR mixed text.

**Acceptance.** Changing a topic status on two tabs shows the stale-edit
flow and loses nothing; streak matches API; recommendation always has a
reason.

---

## 10. Module: sim, Career Reality Simulator (P0)

**Purpose.** Let a student *feel* a role in 15–30 minutes, then convert what
they did into **career fit** and **gaps**: the emotional hook and the data
engine of the loop.
**Users.** Explorer (primary), builder (to re-check fit).

**User stories**
- As an explorer I try a day-in-the-life of a role before committing.
- As a student I see how well I fit, with reasons, not a mystery score.
- As a student I see which skills I lack for a target role and what to do.
- As a student I can pause and resume a run on another device.

**Screens**
| Screen | Content | Actions |
|---|---|---|
| `/simulations` | Catalog cards: role, duration, difficulty, what you'll do | Open |
| `/simulations/[id]` | Role brief, scenario teaser, time estimate, what's measured, "Start" | Start (idempotent run creation) |
| `/simulation-runs/[id]` | **Player**: progress stepper, step content (variable types), "Next", "Save & exit", reflection at the end | Answer, continue, resume |
| Run result | Summary of choices, strengths, reflection prompt, "See my fit" | Continue |
| `/me/career-fit` | Ranked roles with fit level, *why* explanations (which behaviors/skills drove it), confidence of the estimate | Open role → gap report; retake |
| `/me/gap-report` (`?role=`) | Role selector; required skills split into **have evidence / partial / missing**; each gap links to missions/roadmap topics | "Start mission", "Add topic to plan" |

**Step types** (variable `jsonb`; renderer is a registry keyed by step type,
unknown types show a safe fallback + report): *read/brief, choose-one,
choose-many, short-write, code-review/snippet, prioritize/rank, timed
decision*. Each step component is isolated, accessible and testable.

**Components.** `StepRenderer` (registry), `ProgressStepper`, `ReflectionForm`,
`FitChart` (with text alternative), `RoleFitList`, `GapList`, `GapRow`
(skill, state, linked actions).

**Data (indicative).** simulation {id, role_id, title, duration_min, steps
meta}, run {id, state, current_step, started_at}, step {client_step_id, type,
payload, answer}, career_fit {role_id, fit, reasons[], estimate_confidence},
gap {skill_id, state, evidence_summary, suggested_actions[]}.

**States & rules**
- Every step submission carries a **client step id** (idempotent): a double
  tap or retry never duplicates an answer.
- Run is **resumable**: reopening lands on the exact step. Timed steps use
  server time (like rooms).
- Fit is explained, never presented as destiny; always a "retake / explore
  other roles" path. Avoid discouraging language for low fit.
- Reflection text autosaves.

**Copy.** Tone is "explore", not "test": "مفيش إجابة غلط، ده بيوريك شكل الشغل".

**Analytics.** `simulation_started`, `simulation_step_completed`,
`simulation_completed`, `career_fit_viewed`, `gap_report_viewed`,
`gap_action_clicked`.

**A11y / RTL.** Timed steps give an accessible extension path or reduced-time
alternative if the API supports it; charts have text tables; keyboard-only
completion of every step type.

**Edge cases.** Connection loss mid-step (queue answer, show saved-locally
state); user abandons and returns weeks later (offer resume vs restart);
simulation updated while run in progress (run keeps its version); role with
no gaps ("you have evidence for all required skills: next, apply" is a B3
hook, today link to mentors).

**Acceptance.** A run can be interrupted at any step and resumed on another
device; double-tapping "Next" never produces duplicate step records; gap
report always links every gap to at least one action or an honest "no
mission yet".

---

## 11. Module: mission (P0)

**Purpose.** The *Practice* step: real (or realistic) work that produces
something reviewable. The unit of proof.
**Users.** Student builder (primary).

**User stories**
- As a student I pick a mission that closes a gap I care about.
- As a student I see exactly what "done" and "good" mean (rubric) up front.
- As a student I keep a log of my process while I work.
- As a student I upload files and submit with confidence nothing is lost.

**Screens**
| Screen | Content | Actions |
|---|---|---|
| `/missions` | Catalog: cards (skills proved, effort, level, verifier type: mentor/peer/company later), filters (skill, level, from-my-gaps) | Open, filter |
| `/missions/[id]` | Brief, context (real company vs simulated: clearly labelled), deliverables, **rubric preview**, time estimate, prerequisites, verifier type, "Enroll" | Enroll (idempotent) |
| `/missions/[id]/work` | Workspace: brief pinned, **process log** timeline (add entries: decision, problem, learning, link), file area, draft notes, "Submit" | Add log entry, upload, submit |
| Submit dialog | Checklist against rubric (self-check), confirmation of files, warning "you can't edit after submitting" if applicable | Confirm submit (idempotent) |
| `/submissions/[id]` | Status timeline, files, process log (read-only), review result when ready, appeal option | Appeal (when allowed) |

**Components.** `MissionCard`, `RubricView`, `ProcessLog` (+ `LogEntryForm`),
`UploadDropzone`, `SelfCheckList`, `SubmitDialog`, `StatusTimeline`.

**Data (indicative).** mission {id, title, brief, deliverables, rubric
criteria[], skills[], effort, verifier_type, kind}, enrollment {state},
log_entry {id, type, text, created_at}, media {id, state(pending/available),
name, size, content_type}, submission {id, state, submitted_at}.

**Upload behavior (important)**
1. Client checks type/size → `presign` → browser PUTs **directly to storage**
   with progress → `complete`/verify. Show server-verified type/size, not the
   local claim.
2. Per-file states: queued → uploading (%) → verifying → available | failed.
   Cancel, retry, resume where supported. Leaving the page warns if uploads
   are active.
3. Size/type limits shown *before* choosing a file.

**States & rules**
- Draft work autosaves; submitting is explicit and idempotent.
- Process log entries are timestamped and append-friendly; they are part of
  what reviewers see and feed `process_verified`.
- A mission shows clearly whether it is **simulated** or **real company**.

**Copy.** Encourage showing the work: "سجّل قراراتك أثناء الشغل، دي اللي بتفرّق".

**Analytics.** `mission_viewed`, `mission_enrolled`, `process_log_added`,
`upload_completed`, `mission_submitted`.

**A11y / RTL.** Dropzone has a real file button and keyboard path; upload
progress announced at 25/50/75/100 %; timeline is a list with status text.

**Edge cases.** Large file on mobile data (resume/pause); unsupported type;
scanning/verification slow ("still checking" state, never a silent hang);
duplicate submit from two tabs; mission retired mid-work (keep work, show
notice); user leaves with unsaved log entry (draft restore).

**Acceptance.** A 20 MB file uploads on a throttled connection with visible
progress and survives one failed attempt via retry; double-clicking Submit
creates exactly one submission; process log is visible to the reviewer.

---

## 12. Module: verify (P0)

**Purpose.** *Get Verified*: trustworthy review of both **process and
result** by mentors or advanced peers, producing the evidence that gives NEX
its value.
**Users.** Reviewer (mentor or peer), student (receiver).

**User stories**
- As a reviewer I see a queue I can handle and claim work within my capacity.
- As a reviewer I review against a clear rubric, with comments per criterion.
- As a student I understand the outcome, why, and what to do next.
- As a student I can appeal an unfair outcome once, with a reason.

**Screens**
| Screen | Content | Actions |
|---|---|---|
| `/review/queue` | Open items (mission, skill, age, effort), my capacity meter, claimed items | Claim (guarded: show `capacity_reached` clearly), release if allowed |
| `/review/[id]` | Left/top: submission viewer (files, process log, brief). Right/bottom: **rubric form** per criterion (rating + required comment), overall summary, outcome (verified / changes requested) | Save draft, **Submit** (confirm: immutable), report issue |
| Review submitted | Confirmation + next item | Next in queue |
| Student side: in `/submissions/[id]` | Outcome, per-criterion feedback, reviewer type (mentor/peer) label, what happens next, **Appeal** | Appeal once, resubmit when "changes requested" |
| Appeal screen | Reason (required), context | Submit appeal |
| Admin side | Appeals visible in admin (module 17) | |

**Components.** `ReviewQueue`, `CapacityMeter`, `SubmissionViewer`
(file preview: images/PDF/text/code; unsupported → download), `ReviewRubric`,
`RatingScale` (accessible radio group), `ReviewerBadge`, `AppealForm`.

**Data (indicative).** queue_item {submission_id, mission_ref, age,
effort}, claim {state, expires_at?}, review {criteria[{id, rating,
comment}], summary, outcome, submitted_at}, appeal {reason, state}.

**States & rules**
- Claim uses a guarded counter: on capacity reached show how many you hold
  and how to free capacity; never a generic error.
- **Reviews are immutable once submitted.** The only UI after submit is
  read-only display (+ appeal on the student side).
- Review draft autosaves (comments are long); submit is idempotent.
- Peer vs mentor review is labelled everywhere; label affects how the
  student reads the weight of the result.
- Reviewers must not review their own or conflicting work (API enforces;
  UI explains the error).

**Copy.** Feedback guidance for reviewers (inline tips): specific, kind,
actionable. Student result copy is constructive even for "changes requested".

**Analytics.** `review_claimed`, `review_submitted`, `review_outcome_viewed`,
`appeal_submitted`.

**A11y / RTL.** Rubric ratings are radio groups with text labels (not color
only); long comments in RTL/LTR mix render correctly; keyboard shortcuts
optional and discoverable, never required.

**Edge cases.** Claim expires or is taken (`invalid_transition` → refetch);
reviewer opens an item already reviewed; huge files in viewer (lazy,
download fallback); two reviewers (when multi-review exists later); student
withdraws submission mid-review (show state change to reviewer).

**Acceptance.** Reviewer cannot exceed capacity from two tabs; submitted
review has no edit control anywhere; student sees outcome with per-criterion
feedback and an appeal path.

---

## 13. Module: evidence + Proof Profile (P0): the product's heart

**Purpose.** Turn verified work into portable, trustworthy **proof**: evidence
items, per-skill **confidence**, and a public **Proof Profile**.
**Users.** Student (owner), anyone with the link (viewer), employers later.

**User stories**
- As a student I see my evidence per skill and how confident NEX is, and why.
- As a student I control what is public and share my profile link.
- As a viewer I quickly judge a person's real abilities and trust them.
- As a student I understand how to raise confidence in a skill.

**Screens**
| Screen | Content | Actions |
|---|---|---|
| `/evidence` | My evidence list grouped by skill/date; filters (skill, type, visibility) | Open, toggle visibility |
| Evidence detail (drawer/page) | What was done, skill(s), reviewer type & count, date, **process_verified** explained, files/links (as permitted), supersedes chain ("updated version of …") | Change visibility, share |
| `/me/skills` (or tab) | Per-skill **confidence** with breakdown: evidence types, recency, number of reviewers; **"how to improve"** suggestions linking to missions | Start mission |
| `/me/profile` | Edit headline/bio, choose visible evidence, live preview, visibility controls, share link | Save (ETag), copy/share |
| `/p/[handle]` (public) | Header (name, headline, location optional), **confidence summary**, skills grid with `ConfidenceBadge`, evidence list (only public ones), "verified by" trust strip, share, "Report" | Share, report, (later) contact |

**Components.** `ConfidenceBadge`, `ConfidenceBreakdown` (evidence type,
recency, reviewers: shown as labelled facts, not a made-up formula),
`EvidenceCard`, `ProcessVerifiedMark`, `SupersedesChain`, `VisibilityToggle`,
`ProfilePreviewFrame`, `TrustStrip`, `ShareButton`, `OgImage` (server).

**Data (indicative).** evidence_item {id, skill_ids, type, summary,
created_at, reviewers_count, process_verified, supersedes_id, visibility},
skill_confidence {skill_id, level(enum from API), factors{types, recency,
reviewers}}, profile {handle, headline, bio, visibility, version(ETag)}.

**Trust rules (non-negotiable UI behaviors)**
- Render the **confidence level exactly as returned**; no client-side
  calculation, rounding or re-labelling. Enum map is exhaustive (compile-time).
- **Evidence is append-only.** A correction appears as a *new* item linked by
  "updated version of …". There is no "edit evidence" action anywhere.
- `process_verified` is a separate, labelled marker with a tooltip.
- Public page shows **only** what the owner made public; private items are
  invisible, with no "N hidden items" teaser that leaks existence unless the
  owner enabled it.
- Never show reviewer identity beyond what the API returns for public view.

**States & rules.** Empty profile (no evidence yet) shows a guided "your first
proof" path, not a blank page. Public page is ISR + CDN cached with tag
`profile:{handle}`; owner's visibility change triggers revalidation.

**Copy.** Plain-language meaning of each confidence level (from Design
System) shown in tooltips; avoid jargon like "score".

**Analytics.** `evidence_viewed`, `profile_visibility_changed`,
`profile_shared`, `profile_viewed_public` (anonymous, aggregate),
`confidence_breakdown_opened`.

**A11y / RTL.** Public profile is the most-shared page: strongest SEO, OG
image (Arabic-capable), no layout shift, readable without JS for the core
content; confidence conveyed by text + icon; share uses native share when
available.

**Edge cases.** Handle changed (old links: redirect if backend supports, else
404 with message); profile set private after sharing; superseded evidence
(show current, link history); report abuse flow; profile of a suspended user
(404 for public); extremely long names/handles; no-JS crawlers.

**Acceptance.** A verified review produces a visible evidence item for the
owner and, when public, on `/p/[handle]` within the revalidation window;
changing visibility updates the public page; no UI path can edit or delete
evidence.


---

## 14. Module: mentoring (P0 for career; academic kind P1, backend gap)

**Purpose.** Human guidance at the right moments: a mentor session that is
better because the student arrives with a roadmap, notes and evidence.
**Two mentor kinds (product):** **Career mentors** (working engineers) and
**Academic mentors** (TAs, doctors, top students) for course help.
> **Gap:** backend B1 describes mentors, availability, bookings and notes but
> does not name an academic/career distinction. Treat `kind` as a required
> mentor attribute and **confirm with backend** (section 19, G2). Until then
> build the UI generically with a `kind` filter hidden behind a flag.

**Users.** Student, mentor.

**User stories**
- As a student I find a mentor relevant to my track/course and see real
  availability in *my* time zone.
- As a student I book a slot without double-booking surprises.
- As a student I arrive prepared: my roadmap and shared notes are visible to
  the mentor (P1).
- As a mentor I set availability once and manage sessions and notes.

**Screens (student)**
| Screen | Content | Actions |
|---|---|---|
| `/mentors` | Directory: avatar, name, headline, kind (career/academic), skills/courses, language(s), next available slot; filters | Open |
| `/mentors/[id]` | Bio, experience, topics they help with, languages, **SlotPicker**, what to prepare, reviews (when exist) | Select slot → booking dialog |
| Booking dialog | Summary (mentor, time in my TZ + mentor TZ), "what do you want to cover" (short text), attach roadmap/notes (P1), confirm | Confirm (idempotent); handle `slot_taken` inline |
| `/sessions` | Upcoming / past tabs, join link (external meeting link in B1), cancel, notes | Join, cancel, view notes |

**Screens (mentor)**
| Screen | Content | Actions |
|---|---|---|
| `/mentor/availability` | Weekly rules editor (days, hours, session length, buffer, time zone), **preview of expanded slots**, exceptions | Save (ETag), add exception |
| `/mentor/sessions` | Upcoming sessions with student context card (roadmap, goal, shared notes P1) | Join, add notes, cancel |
| Session notes | Notes editor (autosave, ETag), visibility to student | Save |
| Mentor onboarding / application | Application form, status (pending/approved) | Submit; admin approves (module 17) |

**Components.** `MentorCard`, `SlotPicker`, `BookingDialog`, `SessionCard`,
`AvailabilityRulesEditor`, `SlotPreview`, `TimeZoneNote`, `NotesEditor`.

**Data (indicative).** mentor {id, kind, headline, bio, skills/courses,
languages, timezone, approved}, rule {weekday, start, end, length, buffer},
slot {start, end, state}, booking {id, state(held/confirmed/cancelled), slot,
meeting_url}, session_note {text, version}.

**States & rules**
- **Time zones are the #1 bug source.** Always show times in the viewer's
  zone with the other party's zone noted; DST-safe; transmit UTC only.
- Double-booking is impossible server-side; the UI's job is graceful
  `slot_taken`: keep dialog open, refresh slots, suggest nearest alternatives.
- Booking confirmation shows how to join and how to cancel and the policy.
- B1 sessions are free; show **no price UI** but keep the price slot in the
  layout code path behind entitlements (B2).

**Copy.** Booking confirmation reassures and prepares: what to bring.

**Analytics.** `mentor_viewed`, `slot_selected`, `booking_confirmed`,
`booking_cancelled`, `session_notes_saved`.

**A11y / RTL.** SlotPicker is a grouped radio/listbox with full keyboard
use; times announced with date and zone; calendar uses locale week start.

**Edge cases.** Slot taken during dialog; mentor changes rules after slots
exist (existing bookings stay); cancelling close to start; student in
different TZ than mentor; no availability ("notify me when slots open" if
backend supports, else suggest other mentors); meeting link missing.

**Acceptance.** Two users racing for one slot → exactly one succeeds, the
other sees `slot_taken` with alternatives; all times correct across Cairo,
Riyadh and a UTC viewer; mentor can see the student context before the
session.

---

## 15. Module: rooms (study groups) (P0 differentiator)

**Purpose.** Accountability with friends: a room where people study
**together, silently or in sync**, with shared goals and a shared timer. Users
told the founder this matters, so it is a headline feature, not a side tab.
**Users.** Students.

**User stories**
- As a student I join a room (public or via invite link) and see who is here.
- As a student I set a goal for this session and mark it done.
- As a group we run a shared focus timer (e.g. 25/5) that stays in sync.
- As a student I can chat lightly without it becoming a distraction.

**Screens**
| Screen | Content | Actions |
|---|---|---|
| `/rooms` | Directory: my rooms, open rooms (topic, members `n/50`, state), create room | Join, create |
| Create room | Name, topic/track, visibility (public/invite), capacity (≤ limit), timer defaults | Create |
| `/rooms/[id]` | **MemberList** with presence, **GoalList**, **TimerPanel**, **ChatPanel**, ConnectionBadge, leave | Set goal, tick goal, start timer (if allowed), send message |
| Join gate | Preview + "Join"; `room_full` state with alternatives | Join (idempotent) |
| Room end / summary | Focus time, goals done, streak contribution, "invite friends" | Share invite |

**Components.** `RoomCard`, `MemberList`, `PresenceDot`, `GoalList`,
`TimerPanel`, `ChatPanel` (virtualized, jump-to-latest, bidi-safe),
`ConnectionBadge`, `JoinGate`, `InviteLink`.

**Data (indicative).** room {id, title, topic, member_count, capacity,
visibility}, member {user, presence}, goal {user, text, done}, timer
{started_at, duration, phase}, message {id, seq, user, text, status}.

**Realtime behavior (see engineering prompt §4.5 for the protocol)**
- One WebSocket; ordering by `seq`; resync on gap/reconnect; dedupe by id.
- Timer is **display-only** from server time; never advanced locally.
- Message limits enforced in UI (4 KB, 10/s) with clear feedback.

**States & rules**
- Connection states always visible: *connected / reconnecting / offline*.
- Chat is **secondary** to the timer/goals: default to a compact chat, with
  a "focus mode" that hides chat during a running timer (P1).
- Moderation basics (P1): report message, room owner can remove a member;
  profanity/abuse handling is a backend/admin concern, UI only exposes the
  actions that exist.
- Study streak: time spent in a room with a running timer may contribute to
  activity days (backend-defined, UI only reflects it).

**Copy.** Friendly and light: "ذاكروا مع بعض، ومفيش حد لوحده".

**Analytics.** `room_joined`, `room_left`, `room_goal_completed`,
`room_timer_completed`, `room_message_sent` (count only).

**A11y / RTL.** Timer announces start/end and minute marks (not each
second); chat is a live region with polite announcements and a pause option;
presence conveyed by text alt, not dot color alone; message bidi handled per
message.

**Edge cases.** Room full; server restart (code 1012: quiet reconnect);
second device refused (connection limit): clear explanation; clock skew;
member goes offline mid-timer (stays a member, shows away); owner leaves;
mobile tab backgrounded (reconnect + resync on return).

**Acceptance.** Reconnect never duplicates or skips messages; 50-member room
renders smoothly; timers stay within ~1 s across devices; a full room shows
`room_full` with alternatives, never a spinner.

---

## 16. Modules: notify, sync, search

### 16.1 notify (P0)
**Purpose.** Bring the right person back at the right time, without spam.
**Screens.** Bell with unread count + popover (latest 5); `/notifications`
inbox (grouped by day, read/unread, mark all read); settings per category
(in-app/email/push).
**Notification types (product list):** review received, review outcome,
appeal update, booking confirmed/cancelled/reminder, session starting soon,
room invite, streak milestone, mission deadline nudge (P1), content
announcement. Each has an **icon, title key, body key, deep link**.
**Rules.** Inbox is the source of truth; WebSocket is a hint; dedupe is
server-side; actions are idempotent; permission for browser push is asked
only after a user-initiated "Enable notifications" with an explanation.
**Edge cases.** Link to deleted resource (friendly "no longer available");
push blocked (explain how to re-enable); many unread (virtualize).
**Acceptance.** New notification appears in the bell within seconds when
connected and on next load otherwise; marking read persists across devices.

### 16.2 sync / multi-device (P0 plumbing)
**Purpose.** The same account feels consistent across phone and laptop, and
survives bad connections.
**UI surface.** Mostly invisible: an offline banner, a "saved locally,
will sync" micro-state, and a "couldn't sync: review/discard" tray for
permanent failures. Settings shows devices.
**Rules.** Only mutations the backend supports as sync mutations are queued;
everything else is simply disabled offline with a reason. Cursor expiry ⇒
silent full refetch.
**Acceptance.** Edit a note offline, reconnect: applied once; two devices
converge; a corrupt queue item can be discarded by the user.

### 16.3 search (P1)
**Purpose.** Find tracks, skills, missions, mentors, rooms quickly.
**UI.** Command palette (`/` or `Ctrl/Cmd+K`), grouped results by type with
keyboard navigation, recent searches (local), full results page.
**Arabic specifics.** Normalization is **server-side** (alef/yaa/taa-marbuta
variants, diacritics, tatweel); the UI must not pre-normalize in a way that
fights it. Support typing Arabic or Latin skill names.
**Rules.** Debounce, abort in-flight requests, show typo suggestions if the
API offers them, empty state suggests browsing tracks.
**Acceptance.** Golden queries (agreed with backend) return expected top
results in the UI; palette fully keyboard-operable in RTL.

---

## 17. Module: admin (P0 for ops, separate role guard)

**Purpose.** Let the NEX team run the platform safely. Not student-facing.
**Users.** Admin, content ops, (later) support.

**Screens**
| Screen | Content | Actions |
|---|---|---|
| Dashboard | Queue counts: pending mentors, open reports, appeals, flags | Jump to queues |
| Mentor approvals | Applicant details, credentials/links, history | Approve / reject (reason required) |
| Catalog CMS | Tracks/roadmaps/topics/skills/roles with **draft → publish**, version, preview | Edit (ETag), publish, revert |
| Missions & simulations content | Create/edit with rubric builder and step builder (P1) | Save, publish |
| Reports & appeals | Reported content/profiles/messages; evidence appeals | Resolve with outcome + note |
| Feature flags | Key, description, rollout %, targeting, current evaluation | Change (confirm), view audit |
| Audit log (read) | Who did what, when | Filter |

**Rules.** Every destructive/important action has a confirm dialog that
states the effect, requires a reason where appropriate, and shows the
**server-confirmed** result. Admin routes are separate bundle, never
indexed, strict CSP. Content previews render exactly as public pages.

**Acceptance.** Approving a mentor makes them bookable; publishing content
updates public pages via revalidation; every action appears in the audit
log.

---

## 18. Phases beyond F1: extension points only (do not build UI now)

| Item | Phase | What F1 must leave ready |
|---|---|---|
| Payments / Pro (Egyptian cards & wallets) | B2 | Entitlement checks via `/v1/me`; price slot in booking/mission cards; no hard-coded "free" |
| Live Defense (live project defense session) | B2 | `VideoProvider` interface; session types registry |
| Quick Match (instant mentor/peer) | B2 | Presence + realtime layer reusable |
| Employer area (candidate search by evidence, paid trials) | B3 | Separate route group + role; profile page already structured and indexable; contact/“opportunity” CTA placeholder hidden |
| University dashboard (readiness tracking) | B3 | Aggregate-only data model in mind; no student PII exposure design |
| Company-verified missions | B2/B3 | Verifier-type label already generic (`mentor/peer/company`) |

## 19. Product-level gaps and decisions needed (owner: Alaa)

| # | Item | Why it matters | Default if undecided |
|---|---|---|---|
| G1 | Rewards **and penalties** | Founding idea; backend only has streaks | Positive-only in F1, test penalties in pilot |
| G2 | Academic mentoring (TA/doctor/top-student) vs career mentoring | Core to the stated product; backend lacks explicit `kind` | Build generic UI; add `kind` filter behind flag; ask backend |
| G3 | Notes shared with mentor before a session | Part of the stated idea; needs permission model | P1, student opts in per note |
| G4 | Roadmap **suggestion from student data** | Stated flow; B1 advisor is rules-based | Rules-based with visible reason |
| G5 | University faculty/major as a first-class field | Needed for pilot interviews and future university payer | Optional profile fields now |
| G6 | Digit system (Latin vs Arabic-Indic) | Affects every number | Latin |
| G7 | Account deletion + data export flow | Legal/trust; endpoint not in B1 list | Define UI, hide until API exists |
| G8 | Peer-review quality control (calibration, reviewer reputation) | Trust depends on it | Simple rubric + admin appeals in F1 |
| G9 | Selling point / business model | Open per product notes | Not a UI blocker; keep pricing slots latent |
| G10 | Brand copy (landing hero, Arabic voice) | Highest-impact copy | Draft with owner before build |

## 20. Pilot and measurement plan (product)

- **Pilot:** a small group across different faculties; observe the loop end to
  end; interview for friction and willingness to pay.
- **North-star:** students with **≥ 1 verified evidence item** that they
  shared. Supporting: simulation → mission conversion, mission → submission
  completion, review turnaround time, D7/D30 retention, room weekly active.
- **Qualitative checks per release:** can a student explain, in one sentence,
  what the confidence label means? can a viewer trust a profile in 30 s?

## 21. Traceability matrix (module ↔ backend ↔ frontend route)

| Module | Backend module (B1 step) | Primary UI routes | Priority |
|---|---|---|---|
| identity | identity (2) | `/sign-in`, `/verify`, `/settings/*` | P0 |
| catalog | catalog (3) | `/`, `/tracks`, `/roadmaps/[id]`, `/skills` | P0 |
| learning | learning (4) | `/home`, `/learn`, `/learn/roadmaps/[id]` | P0 |
| sim | sim (5) | `/simulations`, `/simulation-runs/[id]`, `/me/career-fit`, `/me/gap-report` | P0 |
| mission | mission (6) | `/missions`, `/missions/[id]`, `/missions/[id]/work`, `/submissions/[id]` | P0 |
| verify | verify (7) | `/review/queue`, `/review/[id]` | P0 |
| evidence | evidence (8) | `/evidence`, `/me/profile`, `/p/[handle]` | P0 |
| mentoring | mentoring (9) | `/mentors`, `/sessions`, `/mentor/*` | P0 / kind P1 |
| rooms | rooms + ws (10) | `/rooms`, `/rooms/[id]` | P0 |
| notify + sync | notify (11) | `/notifications`, bell, sync client | P0 |
| admin | admin (12) | `(admin)/*` | P0 |
| search | search (13) | palette, `/search` | P1 |

