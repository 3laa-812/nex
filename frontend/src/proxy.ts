import createMiddleware from "next-intl/middleware";
import { routing } from "@/shared/i18n/routing";

// Next 16: middleware is now "proxy". Locale negotiation + prefixing only.
// Auth gating happens in route-group layouts (server) and the BFF, not here.
export default createMiddleware(routing);

export const config = {
  // Skip API (BFF), Next internals and files with an extension.
  matcher: "/((?!api|_next|_vercel|.*\\..*).*)",
};
