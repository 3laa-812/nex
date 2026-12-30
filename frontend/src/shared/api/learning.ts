import { api } from "./client";
import type { components } from "./schema";

export type Dashboard = components["schemas"]["Dashboard"];
export type Roadmap = components["schemas"]["Roadmap"];
export type RoadmapSummary = components["schemas"]["RoadmapSummary"];
export type RoadmapStage = components["schemas"]["RoadmapStage"];
export type RoadmapTopic = components["schemas"]["RoadmapTopic"];
export type StudentRoadmap = components["schemas"]["StudentRoadmap"];
export type StudentRoadmapDetail = components["schemas"]["StudentRoadmapDetail"];
export type TopicProgress = components["schemas"]["TopicProgress"];
export type TopicNote = components["schemas"]["TopicNote"];
export type Streak = components["schemas"]["Streak"];
export type TopicStatus = TopicProgress["status"];

const WEAK = /^W\//;

export const etagOf = (res: Response, fallback: number): string =>
  (res.headers.get("etag") ?? `"${fallback}"`).replace(WEAK, "");

/** Start a published roadmap for the caller. */
export async function startRoadmap(roadmapId: string): Promise<boolean> {
  const { response } = await api.POST("/v1/me/roadmaps", { body: { roadmapId } });
  return response.ok;
}

export type TopicUpdateResult =
  | { ok: true; progress: TopicProgress }
  | { ok: false; reason: "conflict" | "failed" };

/** Move one topic. The version from the last read goes back as If-Match. */
export async function updateTopicProgress(
  roadmapId: string,
  topicId: string,
  body: { status?: TopicStatus; note?: string },
  version: string,
): Promise<TopicUpdateResult> {
  const { data, response } = await api.PUT("/v1/me/roadmaps/{id}/topics/{topicId}", {
    params: { path: { id: roadmapId, topicId }, header: { "If-Match": version } },
    body,
  });
  if (response.status === 412) return { ok: false, reason: "conflict" };
  if (!response.ok || !data) return { ok: false, reason: "failed" };
  return { ok: true, progress: data };
}

/** Append a note. clientId makes a retry safe. */
export async function addTopicNote(topicId: string, body: string): Promise<boolean> {
  const { response } = await api.POST("/v1/me/topics/{topicId}/notes", {
    params: { path: { topicId } },
    body: { clientId: crypto.randomUUID(), body },
  });
  return response.ok;
}
