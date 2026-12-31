import "server-only";
import { readPublic } from "./read.server";
import type { components } from "./schema";

type Schema = components["schemas"];

export const getTracks = () => readPublic<Schema["TrackList"]>("/v1/tracks");

/**
 * Resolve only the referenced skills. The contract has no lookup by id, so this
 * follows the cursor until every id is found or the catalogue ends.
 */
export async function getSkills(ids: readonly string[]) {
  const remaining = new Set(ids);
  const matches = new Map<string, Schema["Skill"]>();
  const visited = new Set<string>();
  let cursor: string | null = null;
  while (remaining.size) {
    const query = new URLSearchParams();
    if (cursor) query.set("cursor", cursor);
    const page: Awaited<ReturnType<typeof readPublic<Schema["SkillPage"]>>> =
      await readPublic<Schema["SkillPage"]>(`/v1/skills?${query}`);
    if (page.kind !== "ok") return { matches, failed: true };
    for (const item of page.value.items) if (remaining.delete(item.id)) matches.set(item.id, item);
    cursor = page.value.nextCursor ?? null;
    if (!cursor || visited.has(cursor)) break;
    visited.add(cursor);
  }
  return { matches, failed: false };
}
