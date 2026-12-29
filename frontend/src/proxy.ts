import type { NextRequest } from "next/server";
import createMiddleware from "next-intl/middleware";
import {
  AT,
  RT,
  accessCookieOptions,
  cookieOptions,
  needsRefresh,
  refreshSession,
} from "@/shared/auth/session";
import { routing } from "@/shared/i18n/routing";

const handleLocale = createMiddleware(routing);

// Next 16: middleware is now "proxy". It negotiates the locale and keeps the
// session fresh, because Server Components cannot write cookies. Deciding who
// may see a page stays in route-group layouts (server) and the API.
export default async function proxy(request: NextRequest) {
  const refreshToken = request.cookies.get(RT)?.value;
  const pair =
    refreshToken && needsRefresh(request.cookies.get(AT)?.value)
      ? await refreshSession(refreshToken)
      : null;

  // On the request first, so this render already sees the new token.
  if (pair) {
    request.cookies.set(AT, pair.accessToken);
    request.cookies.set(RT, pair.refreshToken);
  }

  const response = handleLocale(request);
  if (pair) {
    response.cookies.set(AT, pair.accessToken, accessCookieOptions);
    response.cookies.set(RT, pair.refreshToken, cookieOptions);
  }
  return response;
}

export const config = {
  // Skip API (BFF), Next internals and files with an extension.
  matcher: "/((?!api|_next|_vercel|.*\\..*).*)",
};
