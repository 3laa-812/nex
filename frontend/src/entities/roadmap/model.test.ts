import { describe, expect, it } from "vitest";
import type { Roadmap, StudentRoadmapDetail } from "@/shared/api/learning";
import { nextTopic, progressOf, stageViews, topicViews } from "./model";

const text = { ar: "ن", en: "n" };
const roadmap = {
  id: "r1",
  trackId: "t1",
  slug: "frontend",
  title: text,
  summary: text,
  version: 2,
  publishedAt: "2026-12-01T00:00:00Z",
  stages: [
    {
      id: "s1",
      position: 1,
      title: text,
      topics: [
        { id: "a", position: 1, title: text, description: text, outcome: text, skillIds: [], resources: [] },
        { id: "b", position: 2, title: text, description: text, outcome: text, skillIds: [], resources: [] },
      ],
    },
    {
      id: "s2",
      position: 2,
      title: text,
      topics: [{ id: "c", position: 1, title: text, description: text, outcome: text, skillIds: [], resources: [] }],
    },
  ],
} as unknown as Roadmap;

const detail = {
  id: "sr1",
  roadmapId: "r1",
  roadmapVersion: 2,
  status: "active",
  createdAt: "2026-12-01T00:00:00Z",
  topics: [
    { topicId: "a", status: "done", version: 1, updatedAt: "2026-12-02T00:00:00Z" },
    { topicId: "b", status: "doing", version: 1, updatedAt: "2026-12-03T00:00:00Z" },
  ],
} as unknown as StudentRoadmapDetail;

describe("topicViews", () => {
  it("joins progress by topic id and keeps the published order", () => {
    const views = topicViews(roadmap, detail);
    expect(views.map((v) => v.topic.id)).toEqual(["a", "b", "c"]);
    expect(views[0].progress?.status).toBe("done");
    expect(views[2].progress).toBeNull();
  });

  it("works before the roadmap is started", () => {
    expect(topicViews(roadmap, null)).toHaveLength(3);
  });

  it("returns nothing without a roadmap", () => {
    expect(topicViews(null, detail)).toEqual([]);
  });
});

describe("progressOf", () => {
  it("counts only done topics", () => {
    expect(progressOf(topicViews(roadmap, detail))).toEqual({ done: 1, total: 3, percent: 33 });
  });
  it("is zero for an empty roadmap instead of dividing by zero", () => {
    expect(progressOf([])).toEqual({ done: 0, total: 0, percent: 0 });
  });
});

describe("nextTopic", () => {
  it("picks the first topic that is not done", () => {
    expect(nextTopic(topicViews(roadmap, detail))?.topic.id).toBe("b");
  });
  it("is null when everything is done", () => {
    const allDone = {
      ...detail,
      topics: ["a", "b", "c"].map((topicId) => ({ topicId, status: "done", version: 1, updatedAt: "" })),
    } as unknown as StudentRoadmapDetail;
    expect(nextTopic(topicViews(roadmap, allDone))).toBeNull();
  });
});

describe("stageViews", () => {
  it("groups topics under their stage in order", () => {
    const groups = stageViews(topicViews(roadmap, detail));
    expect(groups.map((g) => [g.stage.id, g.topics.length])).toEqual([
      ["s1", 2],
      ["s2", 1],
    ]);
  });
});
