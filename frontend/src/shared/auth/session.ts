// The token pair lives in HttpOnly cookies. The BFF route and the proxy both
// read, rotate and write it through this module.
import { env } from "@/shared/config/env";

export const AT = "nex_at";
export const RT = "nex_rt";

export type TokenPair = { accessToken: string; refreshToken: string; user: unknown };

export const cookieOptions = {
  httpOnly: true,
  sameSite: "lax" as const,
  secure: process.env.NODE_ENV === "production",
  path: "/",
  maxAge: 60 * 60 * 24 * 30,
};

export const accessCookieOptions = { ...cookieOptions, maxAge: 15 * 60 };

/** Refresh this long before expiry, so a token cannot lapse during a request. */
const EXPIRY_MARGIN_MS = 60_000;
/** Stays inside the backend's 30s grace window for a rotated refresh token. */
const REUSE_MS = 10_000;
const TIMEOUT_MS = 5_000;

/**
 * True when there is no access token or it is about to expire. The signature is
 * not checked here: the API does that. This only decides when to rotate.
 */
export function needsRefresh(accessToken: string | undefined, now = Date.now()): boolean {
  if (!accessToken) return true;
  try {
    const payload = accessToken.split(".")[1] ?? "";
    const { exp } = JSON.parse(atob(payload.replace(/-/g, "+").replace(/_/g, "/"))) as {
      exp?: number;
    };
    return typeof exp === "number" && exp * 1000 - now < EXPIRY_MARGIN_MS;
  } catch {
    return false; // Not readable: let the API decide.
  }
}

const recent = new Map<string, Promise<TokenPair | null>>();

async function rotate(refreshToken: string, retry: boolean): Promise<TokenPair | null> {
  const res = await fetch(new URL("/v1/auth/refresh", env.NEX_API_URL), {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ refreshToken }),
    cache: "no-store",
    signal: AbortSignal.timeout(TIMEOUT_MS),
  });
  if (res.ok) {
    const pair = (await res.json()) as Partial<TokenPair>;
    return pair.accessToken && pair.refreshToken ? (pair as TokenPair) : null;
  }
  // Two instances rotating at once: the loser gets a 401, and asking again
  // inside the grace window succeeds.
  if (res.status === 401 && retry) {
    await new Promise((resolve) => setTimeout(resolve, 200));
    return rotate(refreshToken, false);
  }
  return null;
}

/**
 * Exchanges a refresh token for a new pair. Callers that arrive together, or
 * just after, share one rotation so a token is never spent twice.
 */
export function refreshSession(refreshToken: string): Promise<TokenPair | null> {
  const existing = recent.get(refreshToken);
  if (existing) return existing;
  const work = rotate(refreshToken, true)
    .catch(() => null)
    .then((pair) => {
      if (pair) setTimeout(() => recent.delete(refreshToken), REUSE_MS).unref?.();
      else recent.delete(refreshToken);
      return pair;
    });
  recent.set(refreshToken, work);
  return work;
}
