import { AREA_ROLES, hasAnyRole } from "@/shared/auth/roles";
import type { IconName } from "@/shared/ui";

// Every signed-in destination lives here. Add a page to the navigation only once
// its route exists (DESIGN.md §8), so no link ever dead-ends.
export type DestinationKey =
  | "home"
  | "missions"
  | "learn"
  | "rooms"
  | "simulations"
  | "careerFit"
  | "evidence"
  | "mentors"
  | "sessions"
  | "reviewer"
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
const MISSIONS: Destination = {
  key: "missions",
  href: "/missions",
  match: "/missions",
  icon: "check",
};
const LEARN: Destination = { key: "learn", href: "/learn", match: "/learn", icon: "star" };
const ROOMS: Destination = { key: "rooms", href: "/rooms", match: "/rooms", icon: "clock" };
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
const REVIEWER: Destination = {
  key: "reviewer",
  href: "/reviewer/queue",
  match: "/reviewer",
  icon: "eye",
};
const EVIDENCE: Destination = {
  key: "evidence",
  href: "/evidence",
  match: "/evidence",
  icon: "check",
};
const MENTORS: Destination = {
  key: "mentors",
  href: "/mentors",
  match: "/mentors",
  icon: "user",
};
const SESSIONS: Destination = {
  key: "sessions",
  href: "/sessions",
  match: "/sessions",
  icon: "calendar",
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
const PRACTICE: Destination[] = [MISSIONS, LEARN, ROOMS, SIMULATIONS, CAREER_FIT, EVIDENCE, MENTORS, SESSIONS];

/** What the roles from /v1/me may see. Uses the same lists as the route guards. */
export function destinationsFor(roles: readonly string[]) {
  const areas: Destination[] = [];
  if (hasAnyRole(roles, AREA_ROLES.reviewer)) areas.push(REVIEWER);
  if (hasAnyRole(roles, AREA_ROLES.mentor)) areas.push(MENTORING);
  if (hasAnyRole(roles, AREA_ROLES.admin)) areas.push(ADMIN);
  return { main: [HOME], practice: PRACTICE, areas, account: [SETTINGS] };
}

type Groups = ReturnType<typeof destinationsFor>;

/**
 * The phone dock: home, missions, proof and mentors, then "More" with every
 * other destination the role allows, so nothing is unreachable on a phone.
 */
const DOCK: readonly DestinationKey[] = ["home", "missions", "evidence", "mentors"];

export function dockDestinations({ main, practice, areas, account }: Groups) {
  const all = [...main, ...practice, ...areas, ...account];
  const dock = DOCK.flatMap((key) => all.find((item) => item.key === key) ?? []);
  const more = all.filter((item) => !DOCK.includes(item.key));
  return { dock, more };
}

/** The href to mark current, matching whole path segments only. */
export function currentHref(pathname: string, items: readonly { href: string; match: string }[]) {
  return (
    items.find(({ match }) => pathname === match || pathname.startsWith(`${match}/`))?.href ?? ""
  );
}
