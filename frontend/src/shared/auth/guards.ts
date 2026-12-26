import "server-only";

import { redirect } from "next/navigation";
import { getMe, type Me } from "./server";
import { forbiddenPath, hasAnyRole, signInPath, type Role } from "./roles";

/**
 * Guard for a route-group layout. Signed out goes to sign-in; signed in with
 * the wrong role gets the localized forbidden page, never a redirect loop.
 */
export async function requireRoles(
  locale: string,
  required: readonly Role[],
  returnTo?: string,
): Promise<Me> {
  const me = await requireSession(locale, returnTo);
  if (!hasAnyRole(me.roles, required)) redirect(forbiddenPath(locale));
  return me;
}

/** Any signed-in user (the student group: every account starts as a student). */
export async function requireSession(locale: string, returnTo?: string): Promise<Me> {
  const me = await getMe();
  if (!me) redirect(signInPath(locale, returnTo));
  return me;
}
