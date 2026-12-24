import "server-only";

import { env } from "@/shared/config/env";
import type { SessionTokens } from "./tokens";

/**
 * Single-flight refresh: concurrent callers holding the same refresh token
 * await one backend call. Rotation means the second caller's token is already
 * dead, so without this two parallel requests sign the user out.
 *
 * Scope: one Node process. With several instances, two refreshes can still
 * race; the fix is a shared lock (Redis) or a backend grace window, both of
 * which need a decision from the backend owner (frontend/README, "open").
 */
const inFlight = new Map<string, Promise<SessionTokens | null>>();

type RefreshResponse = {
  accessToken: string;
  accessExpiresAt: string;
  refreshToken: string;
  refreshExpiresAt: string;
};

export async function refreshSession(refreshToken: string): Promise<SessionTokens | null> {
  const running = inFlight.get(refreshToken);
  if (running) return running;

  const call = (async (): Promise<SessionTokens | null> => {
    try {
      const res = await fetch(new URL("/v1/auth/refresh", env.NEX_API_URL), {
        method: "POST",
        headers: { "content-type": "application/json", accept: "application/json" },
        body: JSON.stringify({ refreshToken }),
        cache: "no-store",
      });
      if (!res.ok) return null;
      const body = (await res.json()) as RefreshResponse;
      return {
        accessToken: body.accessToken,
        accessExpiresAt: body.accessExpiresAt,
        refreshToken: body.refreshToken,
        refreshExpiresAt: body.refreshExpiresAt,
      };
    } catch {
      return null;
    } finally {
      inFlight.delete(refreshToken);
    }
  })();

  inFlight.set(refreshToken, call);
  return call;
}
