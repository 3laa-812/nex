# 09 — Verification and reviewer workspace

## A. Reviewer queue (`/[locale]/reviewer/queue`)

**Backend contract:** `GET /v1/reviewer/queue`.

- Show only assignments belonging to the authenticated reviewer.
- Filters: due date, mission type, assignment state.
- Queue card: mission, submission attempt, assigned date/due date, review type and remaining capacity if available.
- Empty state distinguishes “no assignments” from “reviewer not activated”.
- Show overdue state without shaming the student.

## B. Review workspace (`/[locale]/reviewer/submissions/[submissionId]`)

**Backend contract:** assignment detail `/v1/reviewer/assignments/{id}`, review submit `/v1/submissions/{id}/reviews`.

### Layout
1. Submission and mission context.
2. Student/team contributor context allowed by policy.
3. Deliverable preview/download links.
4. Process log timeline.
5. Published rubric with criteria and scoring anchors.
6. Criterion-level score + evidence/comment.
7. Overall verdict: verified or needs revision.
8. Final actionable feedback.

### Rules
- Rubric version used for review is fixed to the submission.
- Reviewer cannot score criteria outside rubric bounds.
- Verdict and criterion values are server-validated.
- Conflict-of-interest and previous-review rules are enforced in backend, not UI.
- Do not reveal reviewer private notes to student.
- Avoid bias: evaluate submitted evidence against rubric, not university/name/social popularity.
- A reviewer must explicitly submit; navigating away must not submit a verdict.

## C. Reviewer settings (`/[locale]/reviewer/settings`)

**API:** `PUT /v1/me/reviewer-settings`.

- Configure weekly capacity and supported review types if schema permits.
- Show current assignments and capacity.
- Confirm changes and prevent setting capacity below already-assigned work if backend disallows it.

## D. Mentor application operations

Admin queue uses:
- `GET /v1/admin/mentor-applications`
- approve: `POST /v1/admin/mentor-applications/{id}/approve`
- reject: `POST /v1/admin/mentor-applications/{id}/reject`

Provide application details, evidence/experience, status, reviewer notes and reasoned decision. Approval/rejection requires confirmation and audit trail.

## E. Backend verification checks
- Assignment creation respects reviewer weekly capacity.
- Unique reviewer/submission assignment is enforced.
- Review submission is atomic with state transition and evidence updates.
- Duplicate review attempts return deterministic conflict.
- Assignment state and submission state cannot drift.
- Review notifications are delivered only after transaction commits.
