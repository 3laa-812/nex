import "server-only";
import { getSessionResponse } from "@/shared/auth/server";
import { env } from "@/shared/config/env";
import type { components } from "@/shared/api/schema";

export type Schema = components["schemas"];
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

function session<T>(path: string) {
  return read<T>(getSessionResponse(path));
}

function catalogue<T>(path: string) {
  return read<T>(
    fetch(new URL(path, env.NEX_API_URL), {
      cache: "no-store",
      signal: AbortSignal.timeout(5_000),
    }),
  );
}

export const listSimulations = () => session<Schema["SimulationList"]>("/v1/simulations");
export const getSimulation = (id: string) =>
  session<Schema["Simulation"]>(`/v1/simulations/${id}`);
export const getRun = (id: string) =>
  session<Schema["SimulationRunDetail"]>(`/v1/simulation-runs/${id}`);
export const getFit = () => session<Schema["CareerFit"]>("/v1/me/career-fit");
export const getSkillState = () =>
  session<Schema["SkillStateList"]>("/v1/me/skill-state");
export const getProfile = () =>
  session<Schema["StudentProfile"]>("/v1/me/student-profile");
export const getGap = (id: string) =>
  session<Schema["GapReport"]>(`/v1/me/gap-report?${new URLSearchParams({ role: id })}`);
export const getTracks = () => catalogue<Schema["TrackList"]>("/v1/tracks");

// Resolve only referenced records, without assuming the first page contains them.
async function findReferences<T extends { id: string }>(
  path: string,
  ids: readonly string[],
) {
  const remaining = new Set(ids);
  const matches = new Map<string, T>();
  const visited = new Set<string>();
  let cursor: string | null = null;
  while (remaining.size) {
    const query = new URLSearchParams();
    if (cursor) query.set("cursor", cursor);
    const page: Read<{ items: T[]; nextCursor?: string | null }> = await catalogue(
      `${path}?${query}`,
    );
    if (page.kind !== "ok") return { matches, failed: true };
    for (const item of page.value.items) {
      if (remaining.delete(item.id)) matches.set(item.id, item);
    }
    cursor = page.value.nextCursor ?? null;
    if (!cursor) break;
    if (visited.has(cursor)) return { matches, failed: true };
    visited.add(cursor);
  }
  return { matches, failed: false };
}

export const getSkills = (ids: readonly string[]) =>
  findReferences<Schema["Skill"]>("/v1/skills", ids);
export const getRole = async (id: string) => {
  const { matches, failed } = await findReferences<Schema["JobRole"]>("/v1/job-roles", [
    id,
  ]);
  return { role: matches.get(id), failed };
};
