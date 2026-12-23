# 08 — Missions, teams and submissions

## A. Mission catalogue (`/[locale]/missions`)

**Backend contract:** `/v1/missions`.

- Filters: track, skill, difficulty, individual/team, estimated hours.
- Cards: localized title/brief, difficulty, expected time, skills, deliverable types and availability.
- Tabs or filters must be URL-addressable.
- Show enrollment state and deadline only when returned by API.
- Empty state offers filter reset or target-role change.

## B. Mission detail (`/[locale]/missions/[missionId]`)

- Brief and learning outcome.
- Skills targeted and rubric criteria summary.
- Difficulty, estimated hours, individual/team rules and team size.
- Required/optional deliverables.
- Submission expectations, allowed formats and due date if present.
- CTA: enroll or continue workspace.
- Do not expose private rubric scoring keys if the contract marks them internal.

## C. Enrollment and team workspace (`/[locale]/missions/[missionId]/workspace`)

### Individual
- Enroll via `POST /v1/missions/{id}/enrollments`.
- Show current state, checklist and submission CTA.

### Team
- Create team via `POST /v1/missions/{id}/teams`.
- Join via `POST /v1/teams/{id}/join`.
- Leave via `DELETE /v1/teams/{id}/members/me`.
- Show member list, team capacity, owner/host rules and member status.
- Prevent race conditions: server response is authoritative for capacity.
- Clarify which member can submit and who is recorded as submitter/contributors.

## D. Submission creation

- Create draft via `POST /v1/submissions`.
- Upload artifacts through presign (`POST /v1/uploads/presign`) and completion (`POST /v1/uploads/{id}/complete`).
- Link only completed, authorized uploads to submission.
- Capture required deliverables: repository URL, demo, notebook, report, files as dictated by mission.
- Validate URL and file type/size on both client and server.
- Save draft state; show upload progress, retry and failed upload recovery.
- Do not store large binary files in the application database.

## E. Process log

**API:** `POST/GET /v1/submissions/{id}/process-log`.

Capture meaningful work evidence:
- decision;
- attempt;
- blocker;
- note;
- trade-off.

Each item should have timestamp, author, text and sync state. If offline queue is supported, visibly distinguish pending from synced. Deduplicate retries using client ID. Never silently discard a failed log entry.

## F. Submit and resubmit

- Submit only when required deliverables and required process information pass validation.
- Show confirmation and immutable submission snapshot/version.
- Status lifecycle: draft → submitted → in_review → verified OR needs_revision; subsequent resubmission creates a new attempt/version according to backend rules.
- Show reviewer feedback, rubric criterion scores, revision instructions and next action.
- Resubmit via `POST /v1/submissions/{id}/resubmit`.
- Keep previous attempts accessible; do not overwrite historical feedback.

## G. Submission detail (`/[locale]/submissions/[submissionId]`)

Sections:
1. Current status and attempt number.
2. Mission summary.
3. Deliverables/artifacts.
4. Process log.
5. Review result and rubric feedback.
6. Timeline/audit events.
7. Resubmit CTA when allowed.

## H. Acceptance
- Enrollment is idempotent and one enrollment per student/mission as DB constraints indicate.
- Team capacity cannot be exceeded under concurrent joins.
- Artifact ownership and submission ownership are validated server-side.
- Reviewer verdict is not editable by student.
- A revision preserves old attempt history.
- Upload, process-log and submit failures have recoverable UI.
