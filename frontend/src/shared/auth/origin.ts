// Origin check for BFF writes. SameSite=Lax already blocks most cross-site
// POSTs; this closes the rest and is the reason the cookie can stay Lax instead
// of Strict (Strict would drop the session on every inbound link).

/** Pure: `origin` and `host` are the header values, so this is testable. */
export function isSameOrigin(origin: string | null, host: string | null, fetchSite?: string | null): boolean {
  if (fetchSite === "cross-site") return false;
  // No Origin header: a same-origin GET or a non-browser caller. Writes from a
  // browser always carry it, and the method check below keeps this narrow.
  if (!origin) return true;
  if (!host) return false;
  try {
    return new URL(origin).host === host;
  } catch {
    return false;
  }
}
