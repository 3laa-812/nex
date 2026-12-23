# 05 — Authentication, onboarding and account

## A. Sign-in (`/[locale]/sign-in`)

**Current:** page shell with localized heading; TODO explicitly calls for BFF form and HttpOnly cookies.

### Screen behavior
- Show NEX identity, concise sign-in explanation, supported identity providers and legal links.
- Submit provider proof to BFF; backend exchanges proof and creates/loads account.
- Show provider loading, cancellation, rejected proof, unavailable provider, suspended account, network failure and success.
- On success, fetch `/v1/me/bootstrap` or equivalent and route by server-returned role/onboarding state.
- Preserve safe `returnTo`; reject external redirect destinations.
- Do not create a fake password form if the backend only supports provider exchange.

### Backend tasks
- Configure real provider verification; `Noop.Verify` is not production authentication.
- Validate issuer/audience/signature/nonce/expiry and provider email verification.
- Keep refresh token rotation/revocation server-side.
- Set secure, HttpOnly, SameSite cookies at BFF; enforce CSRF/origin strategy.
- Add rate limits, audit events and auth failure metrics.

### Acceptance
- No token appears in JS, localStorage, URL or logs.
- Invalid/expired proof returns a safe auth error.
- Existing users return to intended page; new users enter onboarding.
- Suspended/deleted users cannot sign in.
- Keyboard and screen-reader accessible; Arabic and English copy complete.

## B. Onboarding (`/[locale]/onboarding`)

### Steps
1. Confirm name and locale.
2. Complete student profile (university, study level/academic year, optional graduation year and location if needed).
3. Choose career track.
4. Choose target job role from the selected track.
5. Explain how NEX uses simulation and mission evidence.
6. Confirm privacy and profile visibility; default private.
7. Finish and land on `/home`.

### Rules
- New accounts start as student according to identity service behavior; role changes/mentor applications must be separate authorized flows.
- Save progress between steps; allow resume.
- Do not ask for sensitive data that is not required.
- Do not require a public profile or social links.

### API
- `/v1/me`, `/v1/me/student-profile`, `/v1/tracks`, `/v1/job-roles`, `/v1/me/bootstrap`.
- Verify exact request/response schema and whether track/role is persisted in profile or another aggregate before implementing.

## C. Profile and account settings

- Profile editor: name, locale, academic details, track/role, optional links and bio.
- Account screen: provider-linked identities, session/security controls, sign out.
- Public visibility is a separate explicit setting from private profile editing.
- Show unsaved changes, validation, save confirmation and retry.
- Avoid exposing internal user IDs or auth provider subjects.

## D. Route protection
- Implement server-side layout checks for student, mentor and admin groups; comments currently identify this as TODO.
- Reviewer access may be a permission independent of mentor role.
- Unauthorized users get localized sign-in; authenticated wrong-role users get 403/forbidden with a safe route back.
