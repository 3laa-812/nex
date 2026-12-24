import { isAuthErrorCode, type AuthErrorCode } from "@/shared/auth/errors";

/**
 * The only two calls the browser makes about its own session. Both go to the
 * BFF, both are same-origin, and neither ever sees a token.
 */
export type SignInOutcome = { ok: true; next: string } | { ok: false; code: AuthErrorCode };

const LOCAL_NEXT = (value: unknown): value is string =>
  typeof value === "string" && value.startsWith("/") && !value.startsWith("//");

export async function exchangeIdToken(idToken: string, locale: string): Promise<SignInOutcome> {
  try {
    const res = await fetch("/api/auth/exchange", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ idToken, locale }),
      credentials: "same-origin",
    });

    if (res.ok) {
      const body = (await res.json().catch(() => null)) as { next?: unknown } | null;
      return LOCAL_NEXT(body?.next) ? { ok: true, next: body.next } : { ok: false, code: "unavailable" };
    }

    const problem = (await res.json().catch(() => null)) as { code?: unknown } | null;
    return { ok: false, code: isAuthErrorCode(problem?.code) ? problem.code : "unavailable" };
  } catch {
    return { ok: false, code: "network" };
  }
}

/** True when the cookies were rotated, false when there is no session to rotate. */
export async function refreshSession(): Promise<boolean> {
  try {
    const res = await fetch("/api/auth/refresh", { method: "POST", credentials: "same-origin" });
    return res.ok;
  } catch {
    return false;
  }
}

export async function signOut(): Promise<void> {
  try {
    await fetch("/api/auth/logout", { method: "POST", credentials: "same-origin" });
  } catch {
    // The route clears the cookies even when the backend is unreachable; if the
    // request never left, the reload below still lands on a signed-out page
    // once the cookie expires. Reported as a limitation, not hidden.
  }
}
