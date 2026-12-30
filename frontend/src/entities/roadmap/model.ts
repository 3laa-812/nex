import type { Roadmap, RoadmapStage, RoadmapTopic, StudentRoadmapDetail, TopicProgress } from "@/shared/api/learning";

/** One topic of a roadmap, joined with the student's own progress on it. */
export type TopicView = {
  topic: RoadmapTopic;
  stage: RoadmapStage;
  progress: TopicProgress | null;
};

/**
 * The catalog snapshot carries the content, the me-scoped detail carries the
 * progress, and only the topic id joins them. Either side can be missing: a
 * student who has not started a roadmap has no detail yet.
 */
export function topicViews(roadmap: Roadmap | null, detail: StudentRoadmapDetail | null): TopicView[] {
  if (!roadmap) return [];
  const byId = new Map((detail?.topics ?? []).map((p) => [p.topicId, p]));
  return roadmap.stages.flatMap((stage) =>
    stage.topics.map((topic) => ({ topic, stage, progress: byId.get(topic.id) ?? null })),
  );
}

/** Counted from topic states only: never a percentage of "skill". */
export function progressOf(views: TopicView[]): { done: number; total: number; percent: number } {
  const total = views.length;
  const done = views.filter((v) => v.progress?.status === "done").length;
  return { done, total, percent: total === 0 ? 0 : Math.round((done / total) * 100) };
}

/** The next thing to do: the first topic that is not done, in roadmap order. */
export function nextTopic(views: TopicView[]): TopicView | null {
  return views.find((v) => v.progress?.status !== "done") ?? null;
}

/** Stages with their topics, so the detail page renders the published order. */
export function stageViews(views: TopicView[]): { stage: RoadmapStage; topics: TopicView[] }[] {
  const stages: { stage: RoadmapStage; topics: TopicView[] }[] = [];
  for (const view of views) {
    const last = stages[stages.length - 1];
    if (last && last.stage.id === view.stage.id) last.topics.push(view);
    else stages.push({ stage: view.stage, topics: [view] });
  }
  return stages;
}
