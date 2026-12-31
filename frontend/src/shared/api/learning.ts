import { api } from "./client";
import { send } from "./result";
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

/** Start a published roadmap for the caller. */
export const startRoadmap = (roadmapId: string) =>
  send(() => api.POST("/v1/me/roadmaps", { body: { roadmapId } }));

/**
 * Move one topic. The version from the last read goes back as If-Match; a topic
 * with no progress record yet is at version 0.
 */
export const updateTopicProgress = (
  roadmapId: string,
  topicId: string,
  status: TopicStatus,
  version: number,
) =>
  send(() =>
    api.PUT("/v1/me/roadmaps/{id}/topics/{topicId}", {
      params: { path: { id: roadmapId, topicId }, header: { "If-Match": `"${version}"` } },
      body: { status },
    }),
  );

/** Append a note. clientId makes a retry replay the first write. */
export const addTopicNote = (topicId: string, body: string, clientId: string) =>
  send(() =>
    api.POST("/v1/me/topics/{topicId}/notes", {
      params: { path: { topicId } },
      body: { clientId, body },
    }),
  );
