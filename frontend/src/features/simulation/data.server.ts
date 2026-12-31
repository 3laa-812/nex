import "server-only";
import { readPublic, readSession as session, type Read } from "@/shared/api/read.server";
import type { components } from "@/shared/api/schema";

export { getSkills, getTracks } from "@/shared/api/catalogue.server";
export type Schema = components["schemas"];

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
    const page: Read<{ items: T[]; nextCursor?: string | null }> = await readPublic(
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

export const getRole = async (id: string) => {
  const { matches, failed } = await findReferences<Schema["JobRole"]>("/v1/job-roles", [
    id,
  ]);
  return { role: matches.get(id), failed };
};
