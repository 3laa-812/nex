# 10 — Evidence profile and public profile

## A. Private evidence profile (`/[locale]/evidence`)

**Backend contract:** `GET /v1/me/evidence`.

### Purpose
A student's structured proof record, not a generic social profile.

### Sections
- Profile summary and target role.
- Verified evidence count and evidence freshness.
- Skills with confidence level, source count and recency.
- Verified mission submissions.
- Simulation signals (visually distinct from verified evidence).
- Mentor feedback or endorsements only if explicit consent and contract support exist.
- Learning/roadmap activity, clearly marked as learning progress rather than verification.

### Evidence semantics
- Every badge/status links to its source submission/review.
- Confidence score must follow backend domain rules, including freshness/decay and superseded evidence handling.
- Explain “how confidence is calculated” in plain language.
- Missing evidence is “not enough evidence”, not “low ability”.
- Do not mix raw simulation score with verified proof.

## B. Visibility controls

**API:** `PATCH /v1/me/profile-visibility`.

- Visibility is private by default.
- Show exact data categories included in a public profile.
- Preview public view before enabling.
- Require explicit confirmation to share.
- Allow revocation; public endpoint must stop exposing data after visibility is disabled.
- Define cache invalidation and search-index removal behavior if a public profile is cached.

## C. Public profile (`/[locale]/u/[handle]` or `/[locale]/profiles/[handle]`)

**Backend contract:** `GET /v1/profiles/{handle}`. Choose one frontend URL convention and map it consistently.

- Public summary, verified skills, verified projects/missions, reviewer verification context permitted by policy.
- Show last-updated date and confidence/freshness.
- Hide email, private notes, bookings, academic/private profile fields and unpublished submissions.
- Handle private, nonexistent, suspended, deleted and revoked profiles with privacy-safe responses.
- Include share/copy link action and social metadata only for public profiles.

## D. Backend/privacy acceptance
- Public API response uses an explicit allowlist DTO, not a serialized private user entity.
- Revocation takes effect promptly.
- Public handle enumeration and scraping are rate-limited.
- No private profile fields leak through nested relationships.
- User can preview exactly what a visitor sees.
