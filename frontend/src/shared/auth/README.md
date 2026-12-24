# shared/auth

The Go backend owns identity (JWT access 15 min + rotating refresh). The
frontend never stores tokens in JS: the BFF (`src/app/api/[...path]`) keeps
them in HttpOnly cookies and does single-flight refresh.

Auth.js / NextAuth v5 is still beta (5.0.0-beta.x), so it is not installed.
Decide before B1 auth work whether to (a) keep this thin custom BFF or
(b) adopt Auth.js as a cookie/session layer over the backend's tokens.

## What slice 1 implements

| File | Job |
| --- | --- |
| `tokens.ts` | Cookie names (`nex_at`, `nex_rt`) and their one set of flags. Pure, so the flags are tested. |
| `roles.ts` | Role matching, the landing path after sign-in, and `safeReturnTo` (same locale only). Pure. |
| `origin.ts` | Same-origin check for BFF writes. Pure. |
| `errors.ts` | The error codes shared by the BFF and the sign-in screen. |
| `http.ts` | `authError`, cookie application, problem-code mapping. |
| `refresh.ts` | Single-flight `POST /v1/auth/refresh`, one call per refresh token. |
| `session.ts` | `getSession`, `getBootstrap`, `requireSession`, `requireRoles`. Server only. |
| `bff.ts` | The pass-through: bearer from the cookie, one refresh-and-retry on a 401. |

Routes: `POST /api/auth/exchange`, `POST /api/auth/refresh`, `POST /api/auth/logout`.
Guards: `(student)` asks for a session; `(mentor)`, `(admin)`, `(reviewer)` ask
for the role. Wrong role → `/[locale]/forbidden`, never a redirect loop.

Identity is Google only, because `POST /v1/auth/exchange` accepts
`{ idToken, provider: "google" }` and nothing else. There is no password form
and no code screen: the product spec's email-code flow would need a contract
first.

## Known limitations (slice 1)

1. **A Server Component cannot rotate cookies.** If the access token has
   expired but the refresh token is alive, a page render looks signed out. The
   sign-in screen runs one silent `POST /api/auth/refresh` first and returns the
   visitor to `returnTo`, so the user does not have to act. The cleaner fix is a
   shared lock (Redis) or a grace window from the backend, still open.
2. **Single-flight is per Node process.** Two instances can still race one
   refresh token. Needs the same backend decision.
3. **No real provider.** `Noop.Verify` rejects every proof until the backend is
   configured with a Google client. `NEXT_PUBLIC_GOOGLE_CLIENT_ID` must also be
   set at build time, or the sign-in screen honestly says it is not configured.
4. **Role mismatch answers 200 and streams the redirect** (Next 16
   `cacheComponents`), so a browser without JavaScript would see the shell
   first. The cheap signed-out case is a real 307 from `proxy.ts`.
5. **No session/device list endpoint**, so "sign out of all other sessions" is
   not built. `POST /v1/auth/logout` with no refresh token revokes every session,
   which is the same outcome with a different label.

## Verifying it

`bash scripts/auth-smoke/smoke.sh` after `pnpm build` runs the built app against
a mock backend and checks the redirect, the cookies, the guards, the BFF, the
refresh rotation and logout. It needs no Postgres, no Go server and no Google
client.
