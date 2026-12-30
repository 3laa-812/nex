import { AREA_ROLES, hasAnyRole } from "@/shared/auth/roles";
import type { IconName } from "@/shared/ui";

// Every signed-in destination lives here. Add a page to the navigation only once
// its route exists (DESIGN.md §8), so no link ever dead-ends.
export type DestinationKey =
  | "home"
  | "learn"
  | "simulations"
  | "careerFit"
  | "mentoring"
  | "admin"
  | "settings";

export type Destination = {
  key: DestinationKey;
  href: string;
  /** Path prefix that marks this destination as current. */
  match: string;
  icon: IconName;
};

const HOME: Destination = { key: "home", href: "/home", match: "/home", icon: "home" };
const LEARN: Destination = { key: "learn", href: "/learn", match: "/learn", icon: "star" };
const SIMULATIONS: Destination = {
  key: "simulations",
  href: "/simulations",
  match: "/simulations",
  icon: "play",
};
const CAREER_FIT: Destination = {
  key: "careerFit",
  href: "/career-fit",
  match: "/career-fit",
  icon: "heart",
};
const MENTORING: Destination = { key: "mentoring", href: "/mentor", match: "/mentor", icon: "calendar" };
const ADMIN: Destination = { key: "admin", href: "/admin", match: "/admin", icon: "lock" };
// Points at the first tab directly; /settings itself only redirects.
const SETTINGS: Destination = {
  key: "settings",
  href: "/settings/profile",
  match: "/settings",
  icon: "settings",
};

/** What every signed-in student may see. */
const PRACTICE: Destination[] = [LEARN, SIMULATIONS, CAREER_FIT];

/** What the roles from /v1/me may see. Uses the same lists as the route guards. */
export function destinationsFor(roles: readonly string[]) {
  const areas: Destination[] = [];
  if (hasAnyRole(roles, AREA_ROLES.mentor)) areas.push(MENTORING);
  if (hasAnyRole(roles, AREA_ROLES.admin)) areas.push(ADMIN);
  return { main: [HOME], practice: PRACTICE, areas, account: [SETTINGS] };
}

type Groups = ReturnType<typeof destinationsFor>;

/**
 * The phone dock holds four (DESIGN.md §8). Home, the two practice pages a
 * student opens most, then the role areas; the account page is one tap away in
 * the header menu on every viewport, so it fills the last slot only when the
 * role areas do not. Career fit and the rest of the practice group stay in the
 * sidebar and are linked from the simulation catalogue.
 */
export function dockDestinations({ main, practice, areas, account }: Groups) {
  return [...main, ...practice.slice(0, 2), ...areas, ...account].slice(0, 4);
}

/** The href to mark current, matching whole path segments only. */
export function currentHref(pathname: string, items: readonly { href: string; match: string }[]) {
  return (
    items.find(({ match }) => pathname === match || pathname.startsWith(`${match}/`))?.href ?? ""
  );
}
