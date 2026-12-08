# shared/auth

The Go backend owns identity (JWT access 15 min + rotating refresh). The
frontend never stores tokens in JS: the BFF (`src/app/api/[...path]`) keeps
them in HttpOnly cookies and does single-flight refresh.

Auth.js / NextAuth v5 is still beta (5.0.0-beta.x), so it is not installed.
Decide before B1 auth work whether to (a) keep this thin custom BFF or
(b) adopt Auth.js as a cookie/session layer over the backend's tokens.
