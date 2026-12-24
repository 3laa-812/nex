import "server-only";

import { NextResponse, type NextRequest } from "next/server";
import { isSameOrigin } from "./origin";
import { clearedCookies, sessionCookies, type CookieSpec, type SessionTokens } from "./tokens";

import type { AuthErrorCode } from "./errors";

export function authError(code: AuthErrorCode, status: number, retryAfter?: string | null): NextResponse {
  const res = NextResponse.json({ code }, { status });
  if (retryAfter) res.headers.set("retry-after", retryAfter);
  res.headers.set("cache-control", "no-store");
  return res;
}

export function applyCookies(res: NextResponse, specs: CookieSpec[]): NextResponse {
  for (const { name, value, options } of specs) res.cookies.set(name, value, options);
  return res;
}

export const applySessionCookies = (res: NextResponse, tokens: SessionTokens) => applyCookies(res, sessionCookies(tokens));
export const clearSessionCookies = (res: NextResponse) => applyCookies(res, clearedCookies());

/** Every auth write: same origin, POST only, never cached. */
export function rejectCrossOrigin(req: NextRequest): NextResponse | null {
  const ok = isSameOrigin(req.headers.get("origin"), req.headers.get("host"), req.headers.get("sec-fetch-site"));
  return ok ? null : authError("origin_mismatch", 403);
}

/** Reads a `{ code }` problem body without trusting its text. */
export function codeFromProblem(status: number, body: unknown): AuthErrorCode {
  const code = typeof body === "object" && body !== null && "code" in body ? (body as { code?: unknown }).code : undefined;
  if (typeof code === "string") {
    if (code.includes("suspend")) return "account_suspended";
    if (code.includes("rate") || code.includes("limit")) return "rate_limited";
    if (code.includes("provider") || code.includes("token") || code.includes("credential")) return "provider_rejected";
  }
  if (status === 401 || status === 403) return "provider_rejected";
  if (status === 429) return "rate_limited";
  return "unavailable";
}
