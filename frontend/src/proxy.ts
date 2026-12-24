import createMiddleware from "next-intl/middleware";
import { NextResponse, type NextRequest } from "next/server";
import { routing } from "@/shared/i18n/routing";
import { ACCESS_COOKIE, REFRESH_COOKIE } from "@/shared/auth/tokens";

// Locale negotiation + prefixing, plus one cheap gate: a visitor with no session
// cookie at all is redirected before the page renders, so the redirect is a real
// 307 that works without JavaScript and carries a returnTo.
//
// This is not the authorization check. Whether the session is valid, and whether
// the role may open the page, is decided server-side in the route-group layouts
// (shared/auth/session.ts) and again by the backend on every request.
const intl = createMiddleware(routing);

const PROTECTED_PREFIXES = [
  "/home",
  "/onboarding",
  "/learn",
  "/simulations",
  "/career-fit",
  "/missions",
  "/submissions",
  "/evidence",
  "/mentors",
  "/bookings",
  "/rooms",
  "/notifications",
  "/settings",
  "/mentor",
  "/admin",
  "/reviewer",
];

export default function proxy(req: NextRequest) {
  const { pathname, search } = req.nextUrl;
  const segments = pathname.split("/").filter(Boolean);
  const prefixed = (routing.locales as readonly string[]).includes(segments[0] ?? "");
  const signedOut = !req.cookies.has(ACCESS_COOKIE) && !req.cookies.has(REFRESH_COOKIE);

  if (prefixed && signedOut) {
    const rest = `/${segments.slice(1).join("/")}`;
    const isProtected = PROTECTED_PREFIXES.some((p) => rest === p || rest.startsWith(`${p}/`));
    if (isProtected) {
      const url = req.nextUrl.clone();
      url.pathname = `/${segments[0]}/sign-in`;
      url.search = `?returnTo=${encodeURIComponent(pathname + search)}`;
      return NextResponse.redirect(url);
    }
  }

  return intl(req);
}

export const config = {
  // Skip API (BFF), Next internals and files with an extension.
  matcher: "/((?!api|_next|_vercel|.*\\..*).*)",
};
