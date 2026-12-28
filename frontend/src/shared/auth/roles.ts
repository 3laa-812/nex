// Pure role and redirect rules. No request, no cookies: everything here is
// testable, and the guards in the route-group layouts are thin wrappers.

/** `Role` in backend/api/openapi.yaml. Unknown strings from the API are kept
 *  out of this union on purpose: a role we do not know grants nothing. */
export const ROLES = ["student", "mentor", "reviewer", "employer", "admin"] as const;
export type Role = (typeof ROLES)[number];

export function isRole(value: string): value is Role {
  return (ROLES as readonly string[]).includes(value);
}

/** Who may enter each role area. Route guards and navigation read the same lists. */
export const AREA_ROLES = {
  mentor: ["mentor", "admin"],
  reviewer: ["reviewer", "admin"],
  admin: ["admin"],
} as const satisfies Record<string, readonly Role[]>;

/** Roles the API returned, filtered to the ones we understand. */
export function knownRoles(roles: readonly string[] | undefined | null): Role[] {
  return (roles ?? []).filter(isRole);
}

/** True when the user holds at least one of `required`. Empty `required` means
 *  "any signed-in user", so it never grants by accident. */
export function hasAnyRole(
  roles: readonly string[] | undefined | null,
  required: readonly Role[],
): boolean {
  if (required.length === 0) return false;
  const held = knownRoles(roles);
  return required.some((role) => held.includes(role));
}

/**
 * Where a signed-in user belongs after sign-in. Onboarding wins over role so a
 * new mentor still answers the onboarding questions the product expects.
 */
export function landingPath(
  locale: string,
  roles: readonly string[] | undefined | null,
  onboardingDone: boolean,
): string {
  if (!onboardingDone) return `/${locale}/onboarding`;
  const held = knownRoles(roles);
  if (held.includes("admin")) return `/${locale}/admin`;
  if (held.includes("mentor")) return `/${locale}/mentor`;
  // Reviewers land on the student home: the review queue ships later, and a
  // link to a route that does not exist yet is worse than one extra click.
  return `/${locale}/home`;
}

export function signInPath(locale: string, returnTo?: string | null): string {
  const safe = safeReturnTo(returnTo, locale);
  return safe
    ? `/${locale}/sign-in?returnTo=${encodeURIComponent(safe)}`
    : `/${locale}/sign-in`;
}

/** Authenticated but wrong role: a page, never a redirect loop. */
export function forbiddenPath(locale: string): string {
  return `/${locale}/forbidden`;
}

/**
 * Only a path inside this locale is a valid destination. Anything absolute,
 * protocol-relative, backslash-escaped or pointing at another locale is
 * dropped rather than "cleaned up", so an open redirect cannot be smuggled in.
 */
export function safeReturnTo(raw: string | null | undefined, locale: string): string | null {
  if (!raw) return null;
  if (raw.length > 512) return null;
  if (!raw.startsWith("/") || raw.startsWith("//")) return null;
  if (raw.includes("\\") || raw.includes("://")) return null;
  if (/[\u0000-\u001f]/.test(raw)) return null;
  const [pathOnly] = raw.split(/[?#]/);
  if (!pathOnly) return null;
  const prefix = `/${locale}`;
  if (pathOnly !== prefix && !pathOnly.startsWith(`${prefix}/`)) return null;
  return raw;
}

/** The locale-aware router adds the prefix itself, so drop it first. */
export function localeLessPath(path: string, locale: string): string {
  const prefix = `/${locale}`;
  if (path === prefix) return "/";
  return path.startsWith(`${prefix}/`) ? path.slice(prefix.length) : path;
}
