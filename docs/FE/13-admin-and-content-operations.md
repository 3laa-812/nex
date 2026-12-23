# 13 — Admin and content operations

## A. Admin overview (`/[locale]/admin`)

**Current:** placeholder route.

Show operational queues and content health, not decorative charts:
- mentor applications pending;
- roadmaps in draft/review;
- rubrics needing publication;
- missions in draft/review;
- submissions awaiting assignment/review, if admin permission allows;
- content quality flags (hard/outdated/broken link).
Every number links to the corresponding filtered queue. If no aggregate endpoint exists, add one deliberately rather than issuing many unrelated client requests.

## B. Mentor application queue

- List applications with status, submitted date and applicant summary.
- Detail view shows application answers and allowed evidence.
- Approve/reject with reason and confirmation.
- Record admin actor, decision, timestamp and reason.
- No silent approval on row click.

## C. Track, skill and role catalogue

- Track list and detail: family, status, position, localized title/description.
- Skill list: track, localized name/description.
- Job role list: track, level, required skills, weights.
- Validate role skill requirements and prevent deleting referenced entities without a migration/deprecation plan.
- Public catalogue endpoints expose only published records.

## D. Roadmap operations

**API:** `/v1/admin/roadmaps` CRUD, submit-review, publish; public `GET /v1/roadmaps`.

- List with draft/review/published/archived status, owner, updated date and version.
- Builder supports ordered stages and topics, linked skill IDs and localized content.
- Preview in Arabic and English.
- Validate required topic metadata, skill links and resource URLs.
- Submit for review.
- Publish immutable version snapshot; show version and publication audit.
- Editing a published roadmap creates a new working version; never mutate the snapshot students already consume.
- Admin detail screen needs dirty-state protection and revision history if supported.

## E. Rubric operations

**API:** `/v1/admin/rubrics` CRUD + publish.

- Rubric title, version, criteria, score anchors and skill mapping.
- Validate criterion weights/levels and total score semantics.
- Publish immutable version; prevent editing a version already used by a submission.
- Preview how a reviewer and student will see criteria.

## F. Mission operations

The current OpenAPI inventory includes student mission read/enrollment operations; admin mission CRUD operations are not obvious in the exposed route list. Confirm authorization and endpoints before implementing full mission editor.
- Mission fields: localized title/brief, track, skills, kind, team limits, difficulty, estimated hours, rubric, deliverables, source, status.
- Draft → review → published workflow.
- Preview student detail.
- Ensure published missions reference published rubrics and valid skills.

## G. Quality flags and moderation

- Roadmap feedback flags: hard, outdated, broken link.
- Admin can triage, assign, resolve and record outcome.
- Do not silently delete feedback; preserve audit trail.
- Admin APIs need pagination, filters, audit and permission tests.

## H. Acceptance
- All mutations have confirmation, validation and audit.
- Public clients cannot fetch drafts.
- Role/permission checks enforced backend-side.
- Published versions are immutable.
- Admin UI has robust empty/error/forbidden states and no fake operational data.
