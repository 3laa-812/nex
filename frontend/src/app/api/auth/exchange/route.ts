import { NextResponse, type NextRequest } from "next/server";
import { env } from "@/shared/config/env";
import { routing } from "@/shared/i18n/routing";
import { authError, codeFromProblem, rejectCrossOrigin, applySessionCookies } from "@/shared/auth/http";
import { landingPath } from "@/shared/auth/roles";
import { getBootstrap } from "@/shared/auth/session";
import type { SessionTokens } from "@/shared/auth/tokens";

/**
 * POST /api/auth/exchange
 *
 * The only place a Google ID token enters the app. The backend verifies it
 * (POST /v1/auth/exchange) and returns the token pair; we keep both tokens in
 * HttpOnly cookies and answer the browser with nothing but where to go next.
 */
type ExchangeResponse = SessionTokens & {
  user: { roles?: string[] };
};

export async function POST(req: NextRequest) {
  const blocked = rejectCrossOrigin(req);
  if (blocked) return blocked;

  const body = (await req.json().catch(() => null)) as { idToken?: unknown; locale?: unknown } | null;
  const idToken = typeof body?.idToken === "string" ? body.idToken : "";
  if (!idToken) return authError("invalid_request", 400);

  const locale =
    typeof body?.locale === "string" && (routing.locales as readonly string[]).includes(body.locale)
      ? body.locale
      : routing.defaultLocale;

  let res: Response;
  try {
    res = await fetch(new URL("/v1/auth/exchange", env.NEX_API_URL), {
      method: "POST",
      headers: { "content-type": "application/json", accept: "application/json" },
      body: JSON.stringify({ idToken, provider: "google" }),
      cache: "no-store",
    });
  } catch {
    return authError("unavailable", 503);
  }

  if (!res.ok) {
    const problem = await res.json().catch(() => null);
    return authError(codeFromProblem(res.status, problem), res.status, res.headers.get("retry-after"));
  }

  const tokens = (await res.json()) as ExchangeResponse;
  // Best effort: a missing bootstrap still lets the user in, landing on /home.
  const bootstrap = await getBootstrap(tokens.accessToken);

  const next = landingPath(locale, tokens.user?.roles, bootstrap?.onboardingDone ?? false);
  const out = NextResponse.json({ next }, { status: 200 });
  out.headers.set("cache-control", "no-store");
  return applySessionCookies(out, tokens);
}
