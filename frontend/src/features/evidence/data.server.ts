import "server-only";
import { getSessionResponse } from "@/shared/auth/server";
import { env } from "@/shared/config/env";
import type { components } from "@/shared/api/schema";

type Schema = components["schemas"];
export type Read<T> = { kind: "ok"; value: T } | { kind: "missing" | "error" };

async function read<T>(response: Promise<Response | null>): Promise<Read<T>> {
  try {
    const res = await response;
    if (res?.status === 404) return { kind: "missing" };
    if (!res?.ok) return { kind: "error" };
    return { kind: "ok", value: (await res.json()) as T };
  } catch {
    return { kind: "error" };
  }
}

const session = <T,>(path: string) => read<T>(getSessionResponse(path));
const open = <T,>(path: string) =>
  read<T>(
    fetch(new URL(path, env.NEX_API_URL), {
      cache: "no-store",
      signal: AbortSignal.timeout(5_000),
    }),
  );

export const getEvidence = () => session<Schema["EvidenceList"]>("/v1/me/evidence");
export const getSkillState = () => session<Schema["SkillStateList"]>("/v1/me/skill-state");
export const getProfile = () => session<Schema["StudentProfile"]>("/v1/me/student-profile");

/** The public profile is readable without a session, like the catalogue. */
export const getPublicProfile = (handle: string) =>
  open<Schema["ProofProfile"]>(`/v1/profiles/${encodeURIComponent(handle)}`);

/** Resolve only the referenced skills, following the cursor. */
export async function getSkills(ids: readonly string[]) {
  const remaining = new Set(ids);
  const matches = new Map<string, Schema["Skill"]>();
  const visited = new Set<string>();
  let cursor: string | null = null;
  while (remaining.size) {
    const query = new URLSearchParams();
    if (cursor) query.set("cursor", cursor);
    const page = await open<Schema["SkillPage"]>(`/v1/skills?${query}`);
    if (page.kind !== "ok") return { matches, failed: true };
    for (const item of page.value.items) if (remaining.delete(item.id)) matches.set(item.id, item);
    cursor = page.value.nextCursor ?? null;
    if (!cursor || visited.has(cursor)) break;
    visited.add(cursor);
  }
  return { matches, failed: false };
}
