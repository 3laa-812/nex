# NEX — Frontend System Design v2

Dec 4, 2026 · @3laa

## 1. Functional requirements

The NEX frontend delivers one loop (Potential → Practice → Proof → Opportunity) on mobile first, in Arabic and English. This version replaces the earlier frontend design and follows the [backend system design](https://claude.ai/code/artifact/cf9a8ce9-2637-484a-8000-06db1a0dfbf4), the [NEX design system](https://claude.ai/code/artifact/11233ffd-f515-4685-947e-acfebf6a3044) and the [FRD](https://claude.ai/code/artifact/f2c93bbb-59d9-4692-8545-d8261d32121d). Where they disagree, section 16 says what was chosen.

| Area | What the user can do | Roles | Release |
| --- | --- | --- | --- |
| Account and onboarding | Sign in, choose a track, answer intake questions, set language, theme and privacy | All | MVP |
| Simulations | Run a Career Reality Simulator, save and resume steps, write a reflection, read the career fit report | Student | MVP |
| Gaps and roadmaps | Read the gap report, pick or get a recommended roadmap, mark topics todo, doing, done, add notes | Student | MVP |
| Missions | Browse, enroll alone or in a team, keep a process log, upload files, submit, follow status, appeal | Student | MVP |
| Verification | Work a review queue, score a rubric, request changes or verify | Mentor, peer | MVP |
| Proof profile | See skills with evidence and confidence, control visibility, share a public page | Student, public | MVP |
| Mentoring | Find mentors, set availability, book free sessions, cancel, keep session notes, join by external meeting link | Student, mentor | MVP |
| Study rooms | Focus, study group and mission rooms: presence, chat, goals, check-ins, shared timer | Student | MVP |
| Dashboard and notifications | Next step, streaks, inbox, web push, read state synced across devices | All | MVP |
| Admin and CMS | Approve mentors, edit content, handle reports, manage flags | Admin | MVP |
| Payments and Pro | Paid sessions with a held slot, subscriptions | Student, mentor | P1 |
| Live defense and video | Live defense, calibration, in-app video | Mentor, student | P1 |
| Employers and universities | Candidate search, invitations, paid trials, company reviews, readiness dashboard | Employer, company reviewer, university | P2 |

### Limits the UI enforces for fast feedback (the server decides)

| Limit | Value |
| --- | --- |
| Upload size | 25 MB per file; multipart above 8 MB |
| Room members | 50 |
| Chat message | 4 KB (count bytes, not characters: Arabic takes about 2 bytes per letter) |
| Chat send rate | 10 messages per second per connection |
| Live connections | 5 per user |
| Skill progress | Never a percentage: confidence level plus evidence |

## 2. Non-functional requirements

Every item on your criteria list has a decision and a way to check it.

| Item | Decision | Checked by |
| --- | --- | --- |
| Responsiveness | Mobile first from 320 px; breakpoints 640, 768, 1024, 1280 px and a 1200 px container (design tokens) | Visual tests at 360, 768, 1280 |
| Mobile and desktop | One responsive web app, installable PWA; bottom tabs on mobile, top bar on desktop; no native app before P2 | Playwright mobile and desktop projects |
| Performance | p75 on mobile 4G: LCP ≤ 2.5 s, INP ≤ 200 ms, CLS ≤ 0.1 | Section 10 budgets in CI and field data |
| Browser support | Chrome, Edge and Firefox 111+, Safari and iOS Safari 16.4+ ([Next.js baseline](https://nextjs.org/docs/architecture/supported-browsers)); Tailwind v4 raises Firefox to 128+ | `browserslist`, Chromium, WebKit and Firefox runs |
| I18n | Arabic (RTL) and English, locale in the URL | Missing-key check, RTL tests |
| Localization | `Intl` numbers, dates, EGP currency, Africa/Cairo and other time zones, Saturday week start for ar-EG | Unit tests per locale |
| Testing strategies | Static, unit, component, contract, end to end, visual, performance, accessibility | Section 14 CI gate |
| Offline support | Read cached core screens; queue safe writes | Offline end-to-end journey |
| Security | Server-side session, CSP, no tokens readable by JavaScript | Section 13, header tests |
| Caching | CDN, server cache for public data, query cache for private data | Cache header tests |
| A/B testing | Server-assigned experiments on non-critical screens | Exposure events |
| Accessibility | WCAG 2.2 AA | axe plus manual screen reader pass |
| HTTP/2 and HTTP/3 | HTTP/3 at the CDN with HTTP/2 fallback; no domain sharding or sprite sheets | CDN configuration check |
| Rendering | Server rendering by default, client rendering only for interactive islands | Section 3 route table |
| Availability | 99.5% for the MVP (FRD); the UI degrades panel by panel, never to a blank page | Error-boundary tests, monitoring |
| Privacy | Consent for analytics, data export and account deletion screens | Release checklist |

## 3. Architecture, stack and rendering

NEX is a server-first Next.js 16 App Router app. Next.js acts as a backend-for-frontend: it renders pages and proxies REST calls, while the Go service owns identity, rules and data.

&#91;embedded content: frontend architecture · browser, Next.js, Go services\]

### Stack

| Concern | Choice | Reason |
| --- | --- | --- |
| Framework | Next.js 16, React 19, `proxy.ts` | Supported release line; [14 and older are no longer maintained](https://endoflife.date/nextjs) |
| Language | TypeScript strict, `noUncheckedIndexedAccess` | Catches missing data at build time |
| Styling | Tailwind CSS v4 mapped to `--nex-*` tokens; Radix primitives, shadcn as a starting point | RTL and themes without duplicate CSS |
| Server state | TanStack Query v5 | Cache, dedupe, retries, optimistic writes |
| UI state | Zustand, one store per feature | Small, selective re-renders |
| Forms | React Hook Form, Zod | Typed validation |
| Auth | NextAuth v5 for the sign-in flow only, wrapped in `shared/auth` | Matches the backend design; replaceable |
| i18n | next-intl, ICU messages | RTL and Arabic plurals |
| API types | `openapi-typescript` from the Go OpenAPI 3.1 file | No silent drift |
| Long lists | TanStack Virtual | Chat, queues, search |
| Quality | Vitest, Testing Library, MSW, Playwright, Storybook | Section 14 |
| Monitoring | Sentry, `web-vitals` | Section 15 |

### Rendering strategy per route

| Route | Strategy | Client JavaScript for |
| --- | --- | --- |
| Landing, pricing, roadmap library | Static, revalidated | Menus, language and theme |
| Public proof profile `/p/[handle]` | Static with on-demand revalidation | Share, evidence expand |
| Sign-in, onboarding | Dynamic | Forms |
| Dashboard, gap report | Streaming SSR with Suspense, query hydration | Small interactive widgets |
| Roadmap | SSR then hydration | Status and notes |
| Simulation, mission workspace | SSR shell, lazy client island | Simulator, editor, uploads |
| Study room | Auth-checked SSR shell, then client only | Everything live |
| Reviewer queue, mentor search | SSR first page, filters in URL | Filtering, scoring |
| Admin | SSR, separate route group and bundle | Tables and editors |

Plain client-side rendering is avoided for first load. Hydration is progressive through Suspense boundaries, so primary actions become usable before secondary panels.

## 4. Component architecture

Code is feature-sliced, imports point one way only, and design-system components live in one place.

```text
src/
  app/[locale]/
    (public)/      landing, library, p/[handle]
    (auth)/        sign-in, onboarding
    (student)/     dashboard, simulations, gaps, roadmap, missions, proof, mentors, rooms
    (mentor)/      queue, availability, sessions
    (admin)/       approvals, content, reports, flags
    api/           backend-for-frontend proxy, revalidate hook
  features/        mission-submit, review, booking, room, simulation, notifications ...
  entities/        mission, evidence, skill, booking, roadmap, user (types, query keys, small views)
  shared/
    ui/            design-system components and primitives
    api/           typed client, errors, retry, idempotency
    realtime/      socket, resume, tab leader
    offline/       IndexedDB, mutation outbox
    auth/ i18n/ flags/ analytics/ motion/ config/
proxy.ts           locale, auth gate, token refresh, CSP
```

Lint rule: `app → features → entities → shared`. A feature never imports another feature.

| Layer | Examples | Fetches data | Holds state |
| --- | --- | --- | --- |
| Primitives | Button, Field, Dialog, Tabs, Toast, Skeleton, Chip | No | Own UI state only |
| Composites | DataList, FileUploader, RubricForm, Timer | No | Controlled or uncontrolled |
| Domain views | SkillCard, MissionCard, MentorRow, LoopStep, ProofStack, VerifiedCoin | No | Presentation only |
| Containers | MissionWorkspace, StudyRoom, ReviewPanel | Yes | Yes |
| Pages | Server components in `app/` | Yes, on the server | No |

### Key screens

```text
DashboardPage (server)
  NextStepHero            the one bold element
  Suspense: LoopProgress  LoopStep x4, ProofStack
  Suspense: MissionList   MissionCard
  Suspense: Sessions      MentorRow

MissionWorkspace (client island)
  MissionBrief            server-rendered children
  ProcessLog              append-only, works offline
  WorkEditor (dynamic)    autosave draft
  FileUploader            uploading, scanning, available, rejected
  SubmitPanel             validate, confirm, status stepper

StudyRoom (client)
  ConnectionBanner, SharedTimer, GoalsBoard
  ParticipantList (max 50), RoomChat (virtualized), Composer

ReviewQueuePage
  QueueFilters (URL), QueueList (cursor)
  ReviewPanel (dynamic)   process log, files, RubricForm, verdict
```

### Rules

- Server components by default; `'use client'` sits as low in the tree as possible.
- Composition over flags: use `children` and slots instead of new boolean props.
- Each instance owns its state, so two cards or two timers never affect each other.
- Every async panel has loading, empty, error, stale and ready states, inside its own error boundary.
- Every shared component covers default, hover, pressed, focus-visible, disabled and loading, in LTR and RTL, light and dark.
- Tokens only: no raw colors, spacing, fonts or easing. CSS is Tailwind utilities with variants through `class-variance-authority`, so no BEM naming layer is needed.
- 3D and tilt effects are client-only, lazy, and off under reduced motion or on touch.
- Mobile bottom bar: Home, Missions, Proof, Mentors. Rooms and the inbox are reached from Home and the top bar.

## 5. Data entities

Server entities are generated from OpenAPI and read from the query cache; component state holds only what the user changes. The shapes below are the intended contract, keeping the API's `snake_case` so there is no mapping layer.

```ts
type ID = string;            // UUIDv7
type ISODate = string;       // UTC
type Role = 'student' | 'mentor' | 'company_reviewer' | 'employer' | 'university' | 'admin';
type Page<T> = { items: T[]; next_cursor: string | null };

type Me = {
  id: ID; handle: string; name: string; avatar_url?: string;
  roles: Role[]; locale: 'ar' | 'en'; numerals: 'latn' | 'arab'; time_zone: string;
  flags: Record<string, boolean>;            // resolved by the backend
  entitlements: string[];
};

type Confidence = 'none' | 'low' | 'medium' | 'high';   // computed by the backend
type Skill = {
  id: ID; name: string; confidence: Confidence;
  process_verified: boolean; evidence_count: number; last_evidence_at?: ISODate;
};
type Evidence = {
  id: ID; skill_id: ID; kind: 'mission' | 'mentor_review' | 'company_review' | 'simulation';
  occurred_at: ISODate; reviewer_name?: string; submission_id?: ID;
  visibility: 'public' | 'private'; supersedes_id?: ID;   // append-only
};
type ProofProfile = { handle: string; name: string; headline?: string; skills: Skill[] };

type Mission = {
  id: ID; title: string; brief: string; kind: 'individual' | 'team';
  source: 'company' | 'simulated'; skill_ids: ID[]; team_size?: number;
  due_at?: ISODate; rubric_id: ID;
};
type SubmissionStatus = 'draft' | 'submitted' | 'in_review' | 'changes_requested' | 'verified' | 'appealed';
type Submission = { id: ID; mission_id: ID; status: SubmissionStatus; version: number; files: FileRef[]; submitted_at?: ISODate };
type FileRef = { id: ID; name: string; size: number; mime: string; state: 'pending' | 'processing' | 'available' | 'rejected' };
type ProcessEntry = { client_id: ID; client_at: ISODate; received_at?: ISODate; text: string };
type Review = { id: ID; submission_id: ID; scores: Record<ID, number>; verdict: 'verified' | 'changes_requested'; comment: string };

type SimulationRun = { id: ID; simulation_id: ID; steps_done: ID[]; state: 'running' | 'reflecting' | 'done' };
type GapReport = { role_id: ID; gaps: { skill_id: ID; have: Confidence; need: Confidence }[]; computed_at: ISODate };
type Roadmap = { id: ID; source: 'chosen' | 'recommended'; topics: Topic[] };
type Topic = { id: ID; title: string; status: 'todo' | 'doing' | 'done'; version: number; notes: Note[] };
type Note = { client_id: ID; text: string; created_at: ISODate };

type Mentor = { id: ID; name: string; kind: 'academic' | 'career'; headline: string; languages: ('ar' | 'en')[]; next_slot_at?: ISODate };
type Booking = { id: ID; mentor_id: ID; starts_at: ISODate; ends_at: ISODate; state: 'held' | 'confirmed' | 'done' | 'cancelled' | 'expired'; hold_expires_at?: ISODate; meeting_url?: string };
type Room = { id: ID; name: string; kind: 'focus' | 'study_group' | 'mission'; member_count: number; capacity: number; timer?: { ends_at: ISODate; label: string } };
type RoomMessage = { id: ID; client_id: ID; seq: number; author_id: ID; text: string; sent_at: ISODate };
type Notification = { id: ID; seq: number; type: string; entity: { type: string; id: ID }; read: boolean; created_at: ISODate };
```

### Component state

```ts
type UploadState =
  | { step: 'idle' }
  | { step: 'uploading'; progress: number }
  | { step: 'scanning'; file_id: ID }
  | { step: 'ready'; file: FileRef }
  | { step: 'failed'; reason: 'type' | 'size' | 'network' | 'rejected' };

type ConnectionState = 'connecting' | 'open' | 'reconnecting' | 'resyncing' | 'offline';
type RoomState = {
  connection: ConnectionState; last_seq: number;
  messages: { by_id: Record<ID, RoomMessage>; ids: ID[] };
  pending: ID[];                    // sent, not yet echoed by the server
  clock_offset_ms: number;
};
type SubmitDraft = { text: string; file_ids: ID[]; base_version: number; idempotency_key: ID };
```

- Derived values are not stored: `isEmpty`, `isOverdue`, roadmap completion and unread count in a loaded list are computed.
- State sits at the top of each tree; children receive props.
- Discriminated unions replace sets of booleans, so impossible states cannot be written.
- Unknown enum values from the server render a neutral fallback.

## 6. Data API (component props)

Props are open for extension and closed for modification: new behaviour arrives as optional props or slots, and existing props never change meaning.

```tsx
type ButtonProps = React.ComponentPropsWithRef<'button'> & {
  variant?: 'primary' | 'secondary' | 'link';
  size?: 'inline' | 'hero';
  loading?: boolean;                 // fixed width, aria-busy
  asChild?: boolean;                 // render as a Next.js Link
};

type SkillCardProps = {
  skill: Skill;
  evidence?: AsyncData<Evidence[]>;  // loaded on first flip
  onRequestEvidence?: (skillId: ID) => void;
  actions?: React.ReactNode;         // slot
  className?: string;                // root only
};

type MissionCardProps = {
  mission: Mission;
  status?: SubmissionStatus;         // decides the button label
  href: string;
  footer?: React.ReactNode;
  className?: string;
};

type AsyncData<T> =
  | { status: 'loading' }
  | { status: 'error'; onRetry: () => void }
  | { status: 'ready'; data: T; stale?: boolean };

type DataListProps<T> = {
  state: AsyncData<T[]>;
  getId: (item: T) => ID;
  renderItem: (item: T) => React.ReactNode;
  empty: React.ReactNode;
  onEndReached?: () => void;         // cursor pagination
  virtualize?: { estimateSize: number };
};

type FileUploaderProps = {
  accept: string[];
  maxBytes: number;
  value: FileRef[];
  onChange: (files: FileRef[]) => void;
  disabled?: boolean;
};

type MissionWorkspaceProps = { missionId: ID; initialData?: Mission };
```

| Rule | Detail |
| --- | --- |
| Data in, events out | Domain views take entities and emit `onX(id or payload)`; they never fetch |
| Customization order | Slots, then a closed `variant` or `size`, then `className` on the root |
| Native behaviour | Forward `ref`, pass through `aria-*` and `data-*` |
| Controlled and uncontrolled | Inputs accept `value` with `onChange`, or `defaultValue` |
| Direction | Props say `start` and `end`, never `left` or `right` |
| Text | Comes from messages or props, never hard-coded in `shared/ui` |
| Confidence | A read-only meter with a text label. It is never an input, because the backend computes it |
| Breaking changes | Add the new prop, deprecate the old one for a release, then remove |

## 7. API design

REST carries data and one WebSocket carries everything live. This matches the backend, which defines no Server-Sent Events endpoint, so the SSE channel in the earlier frontend design is dropped.

| Option | Verdict | Why |
| --- | --- | --- |
| REST with OpenAPI | Used for reads and writes | Cacheable, generated types, the backend contract |
| GraphQL | Not used | One first-party client; the dashboard has an aggregate endpoint |
| WebSocket | Used for rooms, presence, notifications | Two-way, low latency, already built into `ws` |
| SSE | Not now | Possible later fallback from the same event bus |
| Short polling | Fallback only | Used while the socket is blocked: `/v1/sync` every 30 s with backoff |
| Long polling | Not used | Holds connections for no gain over the two above |

### Endpoints the UI calls

| Area | Calls | UI notes |
| --- | --- | --- |
| Auth | `POST /v1/auth/exchange`, `refresh`, `logout`; `GET /v1/me` | Server side only |
| Dashboard | `GET /v1/me/dashboard` | One call, not ten |
| Learning | `GET /v1/me/roadmaps`; `PUT /v1/me/roadmaps/{id}/topics/{topicId}`; `POST /v1/roadmap-advisor/recommendations` | `If-Match` on topic writes |
| Simulations and gaps | `POST /v1/simulations/{id}/runs`; `POST /v1/simulation-runs/{id}/steps`; `GET /v1/me/gap-report?role=` | Client step IDs make retries safe |
| Missions | `GET /v1/missions`; `POST .../enrollments`; `POST /v1/uploads/presign`; `POST /v1/submissions`; `POST .../process-log` | Idempotency key on submit |
| Review | `GET /v1/reviewer/queue`; `POST /v1/submissions/{id}/reviews`; `.../appeals` | Reviews are immutable: confirm first |
| Evidence | `GET /v1/me/evidence`; `GET /v1/profiles/{handle}`; `PATCH /v1/me/profile-visibility` | Public profile is cacheable |
| Mentoring | `GET /v1/mentors`, `.../availability`; `POST /v1/bookings`, `.../cancel`; `PUT .../notes` | Availability may be slightly stale |
| Rooms | `GET/POST /v1/rooms`; `POST .../join`; `GET .../messages?cursor=` | Join returns the ticket |
| Notifications and sync | `GET /v1/notifications`; `POST .../read`; `GET /v1/sync?since=`; `POST /v1/sync/mutations`; `POST /v1/ws/ticket` | Cursor per device |
| Search | `q`, filters and `cursor` on list endpoints | Filters live in the URL |

### Request path and sessions

- Browser calls go to `/api/*` on Next.js, which adds `Authorization: Bearer`. Server components call the Go API directly with the same client.
- Access tokens last 15 minutes and refresh tokens rotate with reuse detection. **Only one refresh may run at a time**; parallel refreshes with the same token would sign the user out.
- Refresh happens in `proxy.ts` and the API route, which can write cookies. Server components cannot. With several Next.js instances, this needs a shared lock or a short backend grace window.

### Contract behaviour

| Response | Client behaviour |
| --- | --- |
| `application/problem+json` | Map `code` to a translated message; show `request_id` in details |
| 401 | One refresh, then sign-in with a return URL |
| 403 / 404 | Permission or not-found screen |
| 409 `slot_taken`, `room_full` | Explain and refetch availability or the room list |
| 409 key still in progress | Wait `Retry-After`, retry with the same key |
| 412 stale `If-Match` | Refetch, then let the user reapply or choose |
| 410 on sync | Full snapshot reload |
| 422 `idempotency_key_reuse` | Report as a client bug |
| 429 | Honour `Retry-After`; show a short wait message |
| 5xx, timeout | GETs retry 3 times with jitter; writes retry only with an idempotency key |

Pagination is keyset only (`limit`, `cursor`, `next_cursor`). Reads time out at 10 s, writes at 30 s, and leaving a screen aborts its requests. One `Idempotency-Key` is created per user action and reused on every retry.

### WebSocket protocol

1. Get a single-use ticket (60 s) and connect to `wss://ws.<domain>/v1?ticket=`.
2. Send `sub` for `user:{id}` and `room:{id}` with `last_seq`.
3. Apply `event` messages in `seq` order. On a gap, resubscribe from the last good `seq`.
4. On `resync`, reload that state over REST.
5. Ping every 25 s. Reconnect with 1 to 30 s backoff and jitter, with a new ticket each time.
6. Share one socket across tabs (Web Locks elects a leader, `BroadcastChannel` relays), which stays inside the 5-connection limit.

**HTTP/2 and HTTP/3** give multiplexing over one connection, so many small chunks are fine. HTTP/2 server push is not used; preload hints and `103 Early Hints` (if the CDN supports it) do that job.

## 8. Data store

Each kind of state has exactly one owner, and data flows one way: action → store → view.

| State | Owner | Examples |
| --- | --- | --- |
| Server data | TanStack Query | Profile, missions, bookings, notifications |
| URL | Router | Filters, tabs, selected item |
| Live feature data | Zustand store per feature | Room messages, presence, connection |
| Shared UI | Zustand | Toasts, sheet open, upload queue |
| Forms | React Hook Form | Booking, rubric, profile |
| Durable local | IndexedDB | Drafts, offline snapshot, mutation outbox |
| Preferences | Cookie | Locale, theme, motion, numerals |
| Session and flags | Server, passed down from `GET /v1/me` | Roles, flags, entitlements |

### Query keys and freshness

```ts
export const missionKeys = {
  all: ['mission'] as const,
  list: (f: MissionFilters) => [...missionKeys.all, 'list', f] as const,
  detail: (id: ID) => [...missionKeys.all, 'detail', id] as const,
};
```

| Data | Stale after | Also refreshed by |
| --- | --- | --- |
| Catalog, roadmaps library | 1 h | Version change |
| Own roadmap | 5 min | Own writes, sync feed |
| Dashboard, own evidence | 60 s | Verification event |
| Submission, review queue | 15–30 s | Live event |
| Mentor availability | 0 | Opening the booking sheet, 409 |

Every query key is scoped to the signed-in user, and the cache is cleared on sign-out.

### Normalized state

Entities that arrive from the socket are stored by ID with a separate order array, so duplicates are harmless and one update changes one place.

```ts
type Table<T> = { by_id: Record<ID, T>; ids: ID[] };
type LiveRoomStore = {
  users: Table<{ id: ID; name: string; avatar_url?: string }>;
  messages: Table<RoomMessage>;     // author_id points into users
  goals: Table<{ id: ID; author_id: ID; text: string; done: boolean }>;
  present_ids: ID[];
};
```

The query cache is not normalized globally. Invalidation by key is enough for REST data.

### Writes

| Write | Strategy |
| --- | --- |
| Topic status, note, mark read, goal check | Optimistic, with rollback and a toast |
| Chat message | Optimistic with `client_id`, marked sending until the server echo |
| Submit work, review verdict, booking, visibility change | Wait for the server; button shows progress |
| Process log, simulation step | Append locally, send through the outbox |

A live event older than the cached `version` is ignored. Small known events patch the cache; all others invalidate the query. After reconnect or resume, active queries refetch.

## 9. Caching and offline support

Public content is cached aggressively; private content is never cached in shared places.

| Layer | What | Policy |
| --- | --- | --- |
| CDN and browser | Hashed JS, CSS, fonts | 1 year, immutable |
| CDN | Landing, library pages | Revalidate in the background |
| CDN and Next.js | Public proof profile | Cached by tag; a signed backend hook revalidates on evidence or visibility change |
| Next.js server | Catalog data | Tagged server cache |
| Next.js server and CDN | Anything private | `no-store`, no exceptions |
| Browser memory | Query cache | Stale-while-revalidate (section 8) |
| IndexedDB | Offline snapshot | Own roadmap, notes, profile, active missions; 7 days |
| Service worker | App shell, static assets, offline page | Never caches `/api` responses |

Hiding evidence must take effect quickly, so a visibility change revalidates the page at once, with a short maximum age as a backstop.

### Offline behaviour (same rules as the backend)

| Data | Offline | On conflict |
| --- | --- | --- |
| Topic status | Queued | Applies if the base version matches, else latest server receipt wins |
| Topic notes, process log | Queued, append-only | None possible |
| Simulation steps | Queued | Idempotent by step ID |
| Mission draft text | Saved locally | Both copies kept; the student chooses |
| Chat | Brief in-memory retry only | Marked failed with resend |
| Booking, submit, review, payment | Disabled with an explanation | Not queued |

- The outbox gives each change a `mutation_id` and replays through `POST /v1/sync/mutations` in order.
- Replay runs on reconnect and on app open. Background Sync is only an enhancement, because Safari lacks it.
- Pending items show "waiting to sync"; rejected ones stay visible until the user resolves them.
- Sign-out warns if changes are unsent, then wipes IndexedDB and removes the push subscription.
- Web push carries only an ID; the service worker calls `/v1/sync` before showing it. Permission is asked after a user action, never on first load.
- The service worker is versioned, prompts before activating an update, and has a remote kill path.

## 10. Performance

Budgets fail the build, and field data decides whether users actually get the speed.

| Metric | Target | Measured |
| --- | --- | --- |
| TTFB | ≤ 600 ms | Field p75 |
| FCP | ≤ 1.8 s | Field p75 |
| LCP | ≤ 2.5 s | Field p75 and lab |
| INP (replaces FID) | ≤ 200 ms | Field p75 |
| CLS | ≤ 0.1 | Field p75 and lab |
| TBT | ≤ 200 ms | Lab |
| TTI | Informational only | Lab |
| Initial JS, gzipped | Landing ≤ 150 KB, other routes ≤ 170 KB | Custom CI size check |
| Lazy chunk / CSS per route | ≤ 120 KB / ≤ 30 KB | CI |
| Lighthouse mobile | Performance ≥ 90, accessibility ≥ 95 | Landing and dashboard |

The JavaScript budgets are tight for React and Next.js. Measure an empty shell in the first week and adjust once, openly, if the baseline makes them impossible.

### Loading

- **Loading sequence (PRPL):** preload the LCP image and primary font, render the route's critical content, prefetch likely next routes, lazy-load the rest.
- **Splitting:** per route by default; `next/dynamic` for editor, simulator, rubric panel, charts, 3D objects.
- **Import on visibility:** evidence lists, dashboard secondary panels, charts.
- **Import on interaction:** file previews, emoji picker, share sheet, video.
- **Prefetch:** visible primary links; query data on hover or touch start. Skipped when Save-Data is on.
- **Critical path:** CSS is static and small; the only blocking inline script sets the theme.
- **Tree shaking:** direct imports, no heavy date or utility libraries, bundle review for every new dependency.
- **Compression and delivery:** Brotli, CDN, HTTP/3.
- **Third parties:** self-host fonts; analytics and error SDK extras load after idle.

### Interaction and memory

- Break long tasks; use `startTransition` and `useDeferredValue` for filtering.
- Debounce search by 250 ms and abort superseded requests.
- Use a Web Worker for file checks and draft diffing.
- Select narrow slices from stores; memoize only after profiling or through React Compiler.
- Virtualize lists above 50 rows. Keep at most 500 chat messages in memory and page older ones.
- Clean up sockets, observers, timers and animation frames. Pause 3D animation off-screen and in hidden tabs.

### Images, media and fonts

- `next/image` with width, height and `sizes`; AVIF with WebP fallback; lazy below the fold; LCP image prioritized.
- SVG for illustrations. Video instead of animated GIFs, with a poster and no autoplay.
- Avatars come from the CDN in fixed sizes; compression happens in the upload pipeline.
- The design system uses several font families. Preload only the locale's text face (Cairo for Arabic, Bricolage Grotesque for English); display and handwriting fonts load without preload.
- `font-display: swap` with metric-matched fallbacks, and at most 5 font files on the critical path.

Skeletons match final size, and banners and toasts overlay instead of pushing content. The paper grain layer must be a static, cheap overlay; remove it on low-end devices if traces show paint cost.

## 11. Accessibility

The target is WCAG 2.2 AA, built into shared components so features inherit it.

| Topic | Rule |
| --- | --- |
| Accessibility tree | Native elements first, so role, name and state are right without extra ARIA |
| Semantics | Landmarks, one `h1`, ordered headings, real tables |
| Links and buttons | `a` for navigation (internal and external), `button` for actions |
| Keyboard | Everything reachable; logical order; no traps; Escape closes overlays |
| Hotkeys | `/` search, `?` help, reviewer next and previous; never single keys while typing, and they can be turned off |
| Skip and return | Skip-to-content link first; back-to-top on long pages |
| Focus | 3 px visible ring; moved on route change and dialog close; never hidden under sticky bars |
| ARIA | Names on icon buttons, `aria-current`, `aria-expanded`, `aria-describedby` |
| Hidden content | Decorative SVG, confetti, coin and blobs are `aria-hidden` |
| Images | Meaningful `alt`; empty `alt` for decoration |
| Contrast | 4.5:1 text, 3:1 UI; only token pairs from the design system. Pink never carries small text |
| Status | Text and icon, never color alone; forced-colors mode supported |
| Targets and zoom | 44 px targets; usable at 320 px and 200% zoom |
| Live updates | Polite announcements for toasts and status; chat announcements can be muted |
| Media | Captions and transcripts; no autoplay |
| Motion | Honour system and in-app reduced motion |
| Forms | Visible labels, `autocomplete`, error summary, `aria-invalid` |
| Virtualized lists | Keep focus on scroll; expose set size and position |
| Dragging and sign-in | A non-drag alternative for any drag; no memory puzzles at sign-in |

Each release gets a keyboard-only pass and screen reader checks (NVDA with Firefox, VoiceOver with Safari, TalkBack with Chrome) in both languages.

## 12. Internationalization, localization and RTL

Arabic is a first-class mode built with English from the first commit, following the design system.

| Concern | Decision |
| --- | --- |
| Routing | `/ar` and `/en`; choice from profile, then cookie, then `Accept-Language` |
| Document | `lang` and `dir` set on the server |
| Layout | Logical properties only; `--nex-dir` mirrors shadows, tilt and motion |
| Mirroring | Arrows, progress and step order mirror; logo, media timelines and code do not |
| Messages | ICU, namespaced by feature, all six Arabic plural forms, no concatenation |
| Loading messages | Send the client only the namespaces its islands use |
| Mixed text | `dir="auto"` on free text, `<bdi>` for names and terms, LTR islands for email, phone, code |
| Numbers | Western digits by default, Arabic digits as a preference, always through `Intl` |
| Dates and money | Gregorian, user time zone shown for sessions, EGP from integer piasters |
| Typography | No letter-spacing or italics in Arabic; line height 1.8 body, 1.3 display |
| Search and sort | `Intl.Collator`; Arabic normalization is done by the backend |
| Server errors | Translated from the stable `code`, not from server text |
| SEO | Localized metadata, `hreflang`, canonical URLs on public pages |
| Checks | Missing keys and missing plural forms fail CI; expansion and RTL pseudo-locales |

## 13. Security

The UI never grants permission: the Go service checks every action, and the frontend limits what an attack could reach.

| Risk | Control |
| --- | --- |
| XSS | React escaping; no raw HTML except sanitized, allow-listed rich text; only `https` and `mailto` user links |
| CSRF | `SameSite=Lax` cookies and an `Origin` check on every `/api` write; writes never use GET |
| Token theft | Tokens only in an encrypted `HttpOnly`, `Secure` cookie; nothing in `localStorage` |
| Proxy abuse (SSRF) | `/api` forwards to the fixed API host and an allow-list of paths and headers |
| Clickjacking | `frame-ancestors 'none'` |
| Man in the middle | HTTPS and `wss` only, HSTS |
| Reverse tabnabbing | `rel="noopener noreferrer"` on new tabs; `ugc nofollow` on user links |
| Third-party assets | Self-host where possible, integrity hashes otherwise, quarterly review |
| Uploads | Client checks type and size; server sniffs and scans; files served from a separate domain by short-lived URLs |
| Data leaks | Server-only modules for secrets; pass minimal objects from server to client components; review `NEXT_PUBLIC_*` |
| Server actions | Treated as public endpoints: validate input and session in each |
| Role access | Route groups guarded on the server, not only in `proxy.ts` |
| Revalidation hook | Signed, timestamped, rejects replays |
| Abuse | Debounce, respect 429, report and mute tools in rooms |
| Logs | No tokens, emails or content; scrubbed error reports |
| Dependencies | Lockfile, audit, secret scanning, patch Next.js promptly |

### Content Security Policy needs two profiles

Nonces force dynamic rendering and disable CDN caching ([Next.js CSP guide](https://nextjs.org/docs/app/guides/content-security-policy)), so one strict policy cannot cover cached pages.

| Pages | Policy | Trade-off |
| --- | --- | --- |
| Signed-in app and sign-in | Per-request nonce with `strict-dynamic` | Rendered on each request |
| Landing, library, public profile | Static policy: `script-src 'self' 'unsafe-inline'`, no third-party scripts | Weaker; user text must never be rendered as HTML there |

Both profiles also set `object-src 'none'`, `base-uri 'self'`, `form-action 'self'`, and a `connect-src` limited to self, storage and the socket host. Both send `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin` and a `Permissions-Policy` that denies camera, microphone and location until video ships. Hash-based integrity in Next.js could tighten public pages, but it is still experimental. Roll out in report-only mode first.

## 14. Testing strategy

Most bugs are caught by fast tests; a few end-to-end journeys protect what must never break.

| Layer | Covers | Tool | When |
| --- | --- | --- | --- |
| Linting | Import boundaries, logical properties, raw colors, a11y | ESLint, Stylelint | Commit, PR |
| Typecheck | Strict TypeScript, generated API types | `tsc` | Commit, PR |
| Unit | Formatters, retry policy, refresh lock, outbox, socket reducer | Vitest | PR |
| Component | Five async states, keyboard, RTL, axe | Testing Library, Storybook | PR |
| Integration | Feature flows against mocks, every error code in section 7 | MSW | PR |
| Contract | Types and mocks match OpenAPI; breaking changes fail | Schema diff | Spec change |
| Snapshot | Small, intentional outputs only | Vitest | PR |
| Visual | Settled shared components and screens, LTR and RTL, light and dark | Playwright screenshots | PR |
| End to end | Critical journeys, three engines, mobile viewport | Playwright | Smoke on PR, full nightly |
| Resilience | Dropped socket, resume, offline replay, slow network | Playwright, mock socket | Nightly |
| Performance | Budgets and vitals | Lighthouse CI, size check | PR |

### Critical journeys

1. Sign up, choose a track, finish onboarding in Arabic.
2. Run a simulation, read the gap report, get a roadmap.
3. Take a mission, go offline, return, submit exactly once.
4. Reviewer verifies; the student's evidence and public profile update.
5. Two students try to book one slot; one gets a clear message.
6. Join a room, lose the connection, reconnect with no lost or duplicate messages.
7. Hide evidence; it disappears from the public profile.
8. Let the access token expire with several requests in flight; the user stays signed in.

A PR merges only when typecheck, lint, tests, contract, budgets, smoke and accessibility checks pass. Each bug fix adds a test that failed before it.

## 15. A/B testing, flags, observability and delivery

The backend owns flags and bucketing, so the frontend only reads on or off and reports what it showed.

### Flags and experiments

- Flags arrive with `GET /v1/me` and are used during server rendering, so nothing flickers.
- Signed-out pages use defaults. A public-page experiment needs a `proxy.ts` rewrite to a cached variant.
- If flags fail to load, new features stay off and core flows stay on.
- Experiments run on onboarding, empty states and dashboard layout. Never on submission, booking, payment, sign-in or how evidence is displayed.
- Log an exposure only when the variant is actually seen. Define the success metric and sample size before starting.
- Every flag has an owner and an expiry date.

### Observability

| Signal | What | Alert |
| --- | --- | --- |
| Errors | Sentry with release, route, role, locale; no personal data | Crash-free sessions below 99.9% |
| Web vitals | By route, device class, locale | p75 over budget for 30 minutes |
| API from the browser | Error rate, latency, `request_id` | Submission failures over 1% |
| Realtime | Connect success, reconnects, resyncs | Connect success drop |
| Offline | Outbox length and age, rejected mutations | Stuck items rising |
| Product funnel | Simulation → mission → verified evidence (with consent) | Reviewed weekly |

### Failure containment

- `error.tsx` per route and an error boundary per panel; cached data stays visible with a retry.
- A chunk that fails to load after a deploy reloads once, then asks the user.
- The client sends its build version so the backend can ask old clients to refresh.

### Delivery

Each PR gets a preview deployment and the full gate. Releases roll out gradually with automatic rollback on error or vitals regressions. API changes stay backward compatible for at least one release. With more than one Next.js instance, the server cache must be shared so revalidation reaches all of them.

## 16. Readiness for implementation

The design is ready to start the foundation phase once the backend items below are agreed.

### To agree with the backend

- [ ] Refresh-token rotation: grace window, or a shared lock in Next.js.
- [ ] `GET /v1/me` returns roles, resolved flags, entitlements, locale preferences.
- [ ] Signed revalidation hook to Next.js when evidence or visibility changes.
- [ ] Push subscription endpoint (register and remove a device).
- [ ] Experiment exposure and consent endpoints, or a chosen analytics tool.
- [ ] Confidence levels as an enum, and the rule for `process_verified`.
- [ ] OpenAPI file in CI before frontend features start.

### Choices made where earlier documents disagreed

| Topic | Earlier | Now |
| --- | --- | --- |
| Next.js | 14 in the design system | 16; update design system section 12, including async `params` |
| Tailwind | v3.4 preset in the design system | v4 theme mapping, same tokens |
| Browsers | iOS Safari 15+ | 16.4+ |
| Live updates | SSE plus WebSocket | One WebSocket, polling fallback |
| Folders | `components/ui` | `src/shared/ui` |
| Confidence stars | Radio group | Read-only meter in product screens |
| MVP scope | Study rooms late, no simulations or admin | FRD scope: all in the MVP |

### Build order

| Step | Scope | Done when |
| --- | --- | --- |
| 0. Foundation | Repo, CI gate, tokens, primitives, i18n and RTL, auth and refresh, API client, errors, flags, monitoring | Budgets measured; journey 8 passes |
| 1. Entry | Onboarding, dashboard, simulations, gap report, roadmaps | Journeys 1 and 2 |
| 2. Proof | Missions, uploads, offline outbox, review, evidence, public profile | Journeys 3, 4 and 7 |
| 3. Mentoring | Search, availability, booking, session notes | Journey 5 |
| 4. Rooms and alerts | Socket, rooms, inbox, web push | Journey 6 |
| 5. Admin and hardening | CMS, moderation, PWA polish, accessibility and load audit | Release checklist passes |

Admin screens needed to seed content (tracks, missions, rubrics, mentor approval) are built alongside the step that depends on them.

### Still open

- [ ] Rubric format: fixed per skill or configurable.
- [ ] Analytics tool and consent wording.
- [ ] Hosting for Next.js and the CDN, and the data region.
- [ ] Whether mentor and company screens use a calmer work-mode style.
- [ ] Native review of the Arabic glossary and form of address.
