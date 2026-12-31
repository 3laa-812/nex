import "server-only";
import { cache } from "react";
import { cookies } from "next/headers";
import { env } from "@/shared/config/env";
import type { components } from "@/shared/api/schema";

export type Me = components["schemas"]["Me"];

async function serverFetch(path: string, token: string): Promise<Response> {
  return fetch(new URL(path, env.NEX_API_URL), {
    headers: { authorization: `Bearer ${token}` },
    cache: "no-store",
    signal: AbortSignal.timeout(8_000),
  });
}

/**
 * Current signed-in user, or null when the session is missing or expired.
 * Cached per request: layouts, guards and pages share one /v1/me call.
 */
export const getMe = cache(async (): Promise<Me | null> => {
  const token = (await cookies()).get("nex_at")?.value;
  if (!token) return null;
  try {
    const res = await serverFetch("/v1/me", token);
    if (!res.ok) return null;
    return (await res.json()) as Me;
  } catch {
    return null;
  }
});

/** Server-side read that keeps the response, for endpoints whose headers the
 *  page needs (the student profile's ETag). */
export async function getSessionResponse(path: string): Promise<Response | null> {
  const token = (await cookies()).get("nex_at")?.value;
  if (!token) return null;
  try {
    return await serverFetch(path, token);
  } catch {
    return null;
  }
}

/** Server-side read against the Go API with the current access token. */
export async function getWithSession<T>(path: string): Promise<T | null> {
  const token = (await cookies()).get("nex_at")?.value;
  if (!token) return null;
  try {
    const res = await serverFetch(path, token);
    if (!res.ok) return null;
    return (await res.json()) as T;
  } catch {
    return null;
  }
}
