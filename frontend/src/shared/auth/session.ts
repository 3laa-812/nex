import "server-only";

import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { env } from "@/shared/config/env";
import type { components } from "@/shared/api/schema";
import { ACCESS_COOKIE } from "./tokens";
import { hasAnyRole, signInPath, type Role } from "./roles";

export type Me = components["schemas"]["Me"];
export type Bootstrap = components["schemas"]["Bootstrap"];

type CallOptions = { accessToken: string; signal?: AbortSignal };

async function call<T>(path: string, { accessToken, signal }: CallOptions): Promise<T | null> {
  try {
    const res = await fetch(new URL(path, env.NEX_API_URL), {
      headers: { authorization: `Bearer ${accessToken}`, accept: "application/json" },
      cache: "no-store",
      signal,
    });
    if (!res.ok) return null;
    return (await res.json()) as T;
  } catch {
    return null;
  }
}

/** Server-side read of the signed-in user, or null. Never refreshes: a Server
 *  Component cannot write cookies, so rotation belongs to the BFF (see
 *  `refresh.ts` and `app/api/auth/refresh`). */
export async function getSession(): Promise<Me | null> {
  const accessToken = (await cookies()).get(ACCESS_COOKIE)?.value;
  if (!accessToken) return null;
  return call<Me>("/v1/me", { accessToken });
}

/** `onboardingDone` and the unread cursor, for deciding where sign-in lands. */
export async function getBootstrap(accessToken: string): Promise<Bootstrap | null> {
  return call<Bootstrap>("/v1/me/bootstrap", { accessToken });
}

/**
 * Guard for a route-group layout. Signed out goes to sign-in; signed in with
 * the wrong role gets the localized forbidden page, never a redirect loop.
 */
export async function requireRoles(locale: string, required: readonly Role[], returnTo?: string): Promise<Me> {
  const me = await getSession();
  if (!me) redirect(signInPath(locale, returnTo));
  if (!hasAnyRole(me.roles, required)) redirect(`/${locale}/forbidden`);
  return me;
}

/** Any signed-in user (the student group: every account starts as a student). */
export async function requireSession(locale: string, returnTo?: string): Promise<Me> {
  const me = await getSession();
  if (!me) redirect(signInPath(locale, returnTo));
  return me;
}
