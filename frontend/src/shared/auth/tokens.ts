// Session cookie names and the one place that decides their flags.
// Pure functions on purpose: no next/headers import, so the flags can be
// tested without a request. Route handlers and the BFF apply the result.

export const ACCESS_COOKIE = "nex_at";
export const REFRESH_COOKIE = "nex_rt";

/** The subset of `TokenPair` this file needs (backend/api/openapi.yaml). */
export type SessionTokens = {
  accessToken: string;
  accessExpiresAt: string;
  refreshToken: string;
  refreshExpiresAt: string;
};

export type CookieOptions = {
  httpOnly: true;
  secure: boolean;
  sameSite: "lax";
  path: "/";
  expires: Date;
};

export type CookieSpec = { name: string; value: string; options: CookieOptions };

const ACCESS_FALLBACK_MS = 15 * 60_000;
const REFRESH_FALLBACK_MS = 30 * 24 * 60 * 60_000;

function expiresAt(iso: string, fallbackMs: number): Date {
  const parsed = Date.parse(iso);
  return new Date(Number.isFinite(parsed) ? parsed : Date.now() + fallbackMs);
}

/**
 * Secure is on outside development: over plain http the browser would drop the
 * cookie and sign-in would silently fail. Tests pass `env` explicitly.
 */
export function isSecureDeployment(nodeEnv: string | undefined = process.env.NODE_ENV): boolean {
  return nodeEnv === "production";
}

/** HttpOnly + SameSite=Lax: unreadable from JS, and the Origin check on writes
 *  (see `assertSameOrigin`) covers the CSRF gap Lax leaves. */
export function sessionCookies(
  tokens: SessionTokens,
  nodeEnv: string | undefined = process.env.NODE_ENV,
): CookieSpec[] {
  const secure = isSecureDeployment(nodeEnv);
  return [
    {
      name: ACCESS_COOKIE,
      value: tokens.accessToken,
      options: {
        httpOnly: true,
        secure,
        sameSite: "lax",
        path: "/",
        expires: expiresAt(tokens.accessExpiresAt, ACCESS_FALLBACK_MS),
      },
    },
    {
      name: REFRESH_COOKIE,
      value: tokens.refreshToken,
      options: {
        httpOnly: true,
        secure,
        sameSite: "lax",
        path: "/",
        expires: expiresAt(tokens.refreshExpiresAt, REFRESH_FALLBACK_MS),
      },
    },
  ];
}

/** Same flags, empty value, already expired: used on logout and on a failed refresh. */
export function clearedCookies(nodeEnv: string | undefined = process.env.NODE_ENV): CookieSpec[] {
  const secure = isSecureDeployment(nodeEnv);
  return [ACCESS_COOKIE, REFRESH_COOKIE].map((name) => ({
    name,
    value: "",
    options: {
      httpOnly: true as const,
      secure,
      sameSite: "lax" as const,
      path: "/" as const,
      expires: new Date(0),
    },
  }));
}
