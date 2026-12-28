import { AREA_ROLES, hasAnyRole } from "@/shared/auth/roles";
import type { IconName } from "@/shared/ui";

// Every signed-in destination lives here. Add a page to the navigation only once
// its route exists (DESIGN.md §8), so no link ever dead-ends.
export type DestinationKey = "home" | "mentoring" | "admin" | "settings";

export type Destination = {
  key: DestinationKey;
  href: string;
  /** Path prefix that marks this destination as current. */
  match: string;
  icon: IconName;
};

const HOME: Destination = { key: "home", href: "/home", match: "/home", icon: "home" };
const MENTORING: Destination = { key: "mentoring", href: "/mentor", match: "/mentor", icon: "calendar" };
const ADMIN: Destination = { key: "admin", href: "/admin", match: "/admin", icon: "lock" };
// Points at the first tab directly; /settings itself only redirects.
const SETTINGS: Destination = {
  key: "settings",
  href: "/settings/profile",
  match: "/settings",
  icon: "settings",
};

/** What the roles from /v1/me may see. Uses the same lists as the route guards. */
export function destinationsFor(roles: readonly string[]) {
  const areas: Destination[] = [];
  if (hasAnyRole(roles, AREA_ROLES.mentor)) areas.push(MENTORING);
  if (hasAnyRole(roles, AREA_ROLES.admin)) areas.push(ADMIN);
  return { main: [HOME], areas, account: [SETTINGS] };
}

/** The href to mark current, matching whole path segments only. */
export function currentHref(pathname: string, items: readonly { href: string; match: string }[]) {
  return (
    items.find(({ match }) => pathname === match || pathname.startsWith(`${match}/`))?.href ?? ""
  );
}
