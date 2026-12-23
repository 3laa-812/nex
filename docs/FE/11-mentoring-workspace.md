# 11 — Mentoring workspace

## A. Mentor discovery (`/[locale]/mentors`)

**API:** `GET /v1/mentors`.

- Search/filter by expertise, track, language, availability and session type only where supported by schema.
- Cards show verified mentor profile fields, expertise and next available slot.
- Clearly label mentor application status/verification.
- Do not display fabricated mentors: current discovery adapter returns an empty list placeholder.
- Empty state should explain that mentor discovery is not yet available if provider is not configured.

## B. Mentor detail (`/[locale]/mentors/[mentorId]`)

- Bio, expertise, languages, session types, review credentials where permitted.
- Availability calendar and timezone.
- Select a slot and session type.
- Show cancellation/rescheduling policy before booking.
- Availability via `GET /v1/mentors/{id}/availability`.

## C. Booking flow

**API:** `POST /v1/bookings`, `GET /v1/me/bookings`, `GET /v1/bookings/{id}`.

- Create a hold/booking with selected slot and session type.
- Show held/confirmed/expired/cancelled states.
- Prevent double booking; server is authoritative.
- If a hold expires, release slot and guide user to choose another.
- Avoid adding payment flow unless product scope explicitly changes.
- Do not show placeholder `meet.example.com` links as real meeting rooms.

## D. Booking detail and session workspace

**API:**
- `/v1/bookings/{id}/brief`
- `/v1/bookings/{id}/cancel`
- `/v1/bookings/{id}/complete`
- `/v1/bookings/{id}/no-show`
- `/v1/bookings/{id}/notes`
- `/v1/bookings/{id}/action-items`
- `/v1/action-items/{id}`
- `/v1/bookings/{id}/feedback`

### Student view
- Session details, mentor, date/time/timezone.
- Personalized brief: roadmap progress, latest skill gap and recent simulation, with clear data provenance.
- Join meeting link only when real provider integration returns one.
- Post-session action items and feedback.

### Mentor view
- Booking context and student-shared learning brief.
- Private mentor notes separated from student-visible summary.
- Action items with owner/due date/status.
- Complete/no-show/cancel actions with confirmation and audit trail.
- Student feedback after completion.

## E. Mentor availability (`/[locale]/mentor/availability`)

- Weekly rules: weekday, start/end, slot length.
- Time-off blocks and overlap validation.
- Save via `PUT /v1/me/availability`.
- Preview generated slots and timezone.
- Warn before deleting availability that has future bookings.

## F. Mentor dashboard (`/[locale]/mentor`)

- Upcoming sessions, outstanding action items, assigned reviews, weekly capacity.
- Each item links to its operational screen.
- Empty states show how to publish availability or request reviewer access.
- Do not conflate mentor role with reviewer permission.

## G. Backend dependencies
- Replace empty discovery adapter with real repository-backed search.
- Replace placeholder meeting provider with approved integration or explicit “meeting link pending” state.
- Verify timezone, DST, hold expiry, overlap, cancellation and no-show semantics.
