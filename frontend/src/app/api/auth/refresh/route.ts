import { NextResponse, type NextRequest } from "next/server";
import { applySessionCookies, authError, clearSessionCookies, rejectCrossOrigin } from "@/shared/auth/http";
import { refreshSession } from "@/shared/auth/refresh";
import { REFRESH_COOKIE } from "@/shared/auth/tokens";

/**
 * POST /api/auth/refresh
 *
 * Rotates the pair in the cookies. Called by the sign-in screen when a visitor
 * still holds a valid refresh cookie (a Server Component cannot rotate it), and
 * by the BFF on a 401. One call per token, however many callers arrive.
 */
export async function POST(req: NextRequest) {
  const blocked = rejectCrossOrigin(req);
  if (blocked) return blocked;

  const refreshToken = req.cookies.get(REFRESH_COOKIE)?.value;
  if (!refreshToken) return authError("not_signed_in", 401);

  const tokens = await refreshSession(refreshToken);
  if (!tokens) {
    const out = authError("not_signed_in", 401);
    return clearSessionCookies(out);
  }

  const out = new NextResponse(null, { status: 204 });
  out.headers.set("cache-control", "no-store");
  return applySessionCookies(out, tokens);
}
