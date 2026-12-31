import "server-only";

import { readPublic, readSession } from "./read.server";
import type {
  Dashboard,
  Roadmap,
  RoadmapSummary,
  StudentRoadmap,
  StudentRoadmapDetail,
  Streak,
} from "./learning";

export const fetchDashboardServer = () => readSession<Dashboard>("/v1/me/dashboard");
export const fetchStreakServer = () => readSession<Streak>("/v1/me/streak");
export const fetchMyRoadmapsServer = () => readSession<{ items: StudentRoadmap[] }>("/v1/me/roadmaps");
/** `missing` means the student has not started this roadmap. */
export const fetchMyRoadmapServer = (id: string) =>
  readSession<StudentRoadmapDetail>(`/v1/me/roadmaps/${encodeURIComponent(id)}`);

/** The published snapshot: public, so no session is needed. */
export const fetchRoadmapServer = (id: string) =>
  readPublic<Roadmap>(`/v1/roadmaps/${encodeURIComponent(id)}`);
export const fetchRoadmapCatalogServer = (trackId?: string) =>
  readPublic<{ items: RoadmapSummary[] }>(
    `/v1/roadmaps${trackId ? `?${new URLSearchParams({ trackId })}` : ""}`,
  );
