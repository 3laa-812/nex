# 06 — Student dashboard and learning roadmap

## A. Student dashboard (`/[locale]/home`)

**Current:** placeholder route. **Backend contract:** `/v1/me/dashboard`, `/v1/me/activity`, `/v1/me/skill-state`, `/v1/me/gap-report`.

### Purpose
Give the student one clear next action, not a wall of metrics.

### Layout
1. Welcome/header with selected target role.
2. “Continue your next step” primary card: active mission, roadmap topic, or simulation recommendation (choose by explicit prioritization rules).
3. Progress summary: roadmap progress and verified evidence count, only when backed by API.
4. Skill confidence summary with freshness/recency explanation.
5. Upcoming mentor booking / room session.
6. Recent activity timeline.
7. Secondary shortcuts: explore missions, continue roadmap, run simulation.

### Rules
- Do not invent streaks if no streak endpoint/data exists.
- Do not show empty charts as zero performance.
- If no onboarding data, route to onboarding.
- If no evidence exists, explain how to create the first proof.
- Avoid implying that roadmap completion equals verified skill.

### Acceptance
- Dashboard is useful with zero activity and with populated data.
- Cards link to real routes and respect role permissions.
- Data freshness and empty states are clear.

## B. Roadmap list (`/[locale]/learn`)

### Behavior
- List published roadmaps relevant to selected track/role.
- Show title, summary, version, stage count and progress when available.
- Allow the student to open a roadmap and continue progress.
- Do not expose draft/review roadmaps to students.
- If no roadmap exists for the selected track, show an honest empty state and a way to change target role/contact support.

### API
- `GET /v1/roadmaps`; confirm filters/pagination and selected-role semantics.

## C. Roadmap detail (`/[locale]/learn/[roadmapId]`)

### Layout
- Roadmap header + published version.
- Stage navigation/timeline.
- Topics grouped under stages.
- Topic status (not started / in progress / done) with updated date.
- Progress indicator calculated from topic states; distinguish completed learning from verified evidence.
- Feedback action: hard, outdated, broken link (if supported).

### API
- `GET /v1/roadmaps/{id}`
- `GET /v1/roadmaps/{id}/progress`
- `PATCH /v1/roadmaps/{id}/progress`
- `POST`/advisor operation `/v1/roadmap-advisor/recommendations` only after useful rules/catalog integration exists.

## D. Topic detail

- Show learning objective, localized content/resources, estimated time if available, related skills and completion criteria.
- Mark in progress/done with optimistic update only after server validation.
- Persist optional note if API supports it.
- Show resource failure state and allow flagging broken links.
- Never fabricate content or resource links when the published snapshot is incomplete.

## E. Learning data rules
- Published roadmap snapshots are immutable/versioned; student reads should use published snapshot, not mutable admin working copy.
- If a roadmap version changes, show which version the student's progress belongs to and define migration behavior.
- Advisor currently returns an empty list placeholder; do not design it as an AI chatbot. Build transparent deterministic recommendations after catalog integration.
