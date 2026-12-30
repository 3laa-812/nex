import "server-only";
import { getSessionResponse } from "@/shared/auth/server";
import { env } from "@/shared/config/env";
import type { components } from "@/shared/api/schema";
import type { MissionFilters } from "./model";
import { filterQuery } from "./model";

type Schema = components["schemas"];
type Read<T> = { kind: "ok"; value: T } | { kind: "missing" | "error" };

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
const catalogue = <T,>(path: string) =>
  read<T>(
    fetch(new URL(path, env.NEX_API_URL), {
      cache: "no-store",
      signal: AbortSignal.timeout(5_000),
    }),
  );

export const listMissions = (filters: MissionFilters) => {
  const query = filterQuery(filters);
  return session<Schema["MissionList"]>(`/v1/missions${query ? `?${query}` : ""}`);
};
export const getMission = (id: string) => session<Schema["Mission"]>(`/v1/missions/${id}`);
export const getSubmission = (id: string) => session<Schema["Submission"]>(`/v1/submissions/${id}`);
export const getProcessLog = (id: string) =>
  session<Schema["ProcessLogList"]>(`/v1/submissions/${id}/process-log`);
export const getTracks = () => catalogue<Schema["TrackList"]>("/v1/tracks");

/** Resolve only the referenced skills, following the cursor like the simulation reads. */
export async function getSkills(ids: readonly string[]) {
  const remaining = new Set(ids);
  const matches = new Map<string, Schema["Skill"]>();
  const visited = new Set<string>();
  let cursor: string | null = null;
  while (remaining.size) {
    const query = new URLSearchParams();
    if (cursor) query.set("cursor", cursor);
    const page = await catalogue<Schema["SkillPage"]>(`/v1/skills?${query}`);
    if (page.kind !== "ok") return { matches, failed: true };
    for (const item of page.value.items) if (remaining.delete(item.id)) matches.set(item.id, item);
    cursor = page.value.nextCursor ?? null;
    if (!cursor || visited.has(cursor)) break;
    visited.add(cursor);
  }
  return { matches, failed: false };
}
