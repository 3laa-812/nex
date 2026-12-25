import "server-only";

import { env } from "@/shared/config/env";
import { getSessionResponse } from "@/shared/auth/server";
import type { ProfileSnapshot, Track } from "./profile";
import type { components } from "./schema";

const WEAK = /^W\//;

/**
 * Server Components cannot use the browser client: its base URL is relative.
 * The profile also needs its ETag, so this reads the response, not just JSON.
 */
export async function fetchStudentProfileServer(): Promise<ProfileSnapshot | null> {
  const res = await getSessionResponse("/v1/me/student-profile");
  if (!res || !res.ok) return null;
  const profile = (await res.json()) as components["schemas"]["StudentProfile"];
  const raw = res.headers.get("etag");
  return { profile, etag: raw ? raw.replace(WEAK, "") : `"${profile.version}"` };
}

/** Tracks are public and cacheable; no session needed. */
export async function fetchTracksServer(): Promise<Track[]> {
  try {
    const res = await fetch(new URL("/v1/tracks", env.NEX_API_URL), { cache: "no-store" });
    if (!res.ok) return [];
    const body = (await res.json()) as { items?: Track[] };
    return body.items ?? [];
  } catch {
    return [];
  }
}
