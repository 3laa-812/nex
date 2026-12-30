import "server-only";

import { env } from "@/shared/config/env";
import { getSessionResponse } from "@/shared/auth/server";
import type {
  Dashboard,
  Roadmap,
  RoadmapSummary,
  StudentRoadmap,
  StudentRoadmapDetail,
  Streak,
} from "./learning";

async function read<T>(path: string): Promise<T | null> {
  const res = await getSessionResponse(path);
  if (!res || !res.ok) return null;
  try {
    return (await res.json()) as T;
  } catch {
    return null;
  }
}

/** The dashboard is optional in practice: a student with no activity still
 *  gets an object, but a backend without the module answers 404. */
export async function fetchDashboardServer(): Promise<Dashboard | null> {
  return read<Dashboard>("/v1/me/dashboard");
}

export async function fetchStreakServer(): Promise<Streak | null> {
  return read<Streak>("/v1/me/streak");
}

export async function fetchMyRoadmapsServer(): Promise<StudentRoadmap[]> {
  const body = await read<{ items?: StudentRoadmap[] }>("/v1/me/roadmaps");
  return body?.items ?? [];
}

export async function fetchMyRoadmapServer(id: string): Promise<StudentRoadmapDetail | null> {
  return read<StudentRoadmapDetail>(`/v1/me/roadmaps/${id}`);
}

/** The published snapshot: public, so no session is needed. */
export async function fetchRoadmapServer(id: string): Promise<Roadmap | null> {
  try {
    const res = await fetch(new URL(`/v1/roadmaps/${id}`, env.NEX_API_URL), { cache: "no-store" });
    if (!res.ok) return null;
    return (await res.json()) as Roadmap;
  } catch {
    return null;
  }
}

export async function fetchRoadmapCatalogServer(trackId?: string): Promise<RoadmapSummary[]> {
  try {
    const url = new URL("/v1/roadmaps", env.NEX_API_URL);
    if (trackId) url.searchParams.set("trackId", trackId);
    const res = await fetch(url, { cache: "no-store" });
    if (!res.ok) return [];
    const body = (await res.json()) as { items?: RoadmapSummary[] };
    return body.items ?? [];
  } catch {
    return [];
  }
}
