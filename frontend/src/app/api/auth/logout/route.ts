import { NextResponse, type NextRequest } from "next/server";
import { env } from "@/shared/config/env";
import { clearSessionCookies, rejectCrossOrigin } from "@/shared/auth/http";
import { REFRESH_COOKIE } from "@/shared/auth/tokens";

/**
 * POST /api/auth/logout
 *
 * Revokes the session server-side, then clears the cookies locally. Clearing
 * happens even when the backend call fails: a user who asked to leave must not
 * keep a session because the API was down.
 */
export async function POST(req: NextRequest) {
  const blocked = rejectCrossOrigin(req);
  if (blocked) return blocked;

  const refreshToken = req.cookies.get(REFRESH_COOKIE)?.value;
  if (refreshToken) {
    try {
      await fetch(new URL("/v1/auth/logout", env.NEX_API_URL), {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ refreshToken }),
        cache: "no-store",
      });
    } catch {
      // Fall through: the cookies are cleared either way.
    }
  }

  const out = new NextResponse(null, { status: 204 });
  out.headers.set("cache-control", "no-store");
  return clearSessionCookies(out);
}
