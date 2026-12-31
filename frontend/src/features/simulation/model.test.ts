import { positionIn } from "./model";
import { describe, expect, it } from "vitest";
import { isId, localized, supportedGap } from "./model";

const skillId = "00000000-0000-7000-8000-000000000001";
const gap = { skillId, requiredLevel: 3, currentLevel: 0, gap: 3 };
const state = { skillId, level: 0, updatedAt: "2026-12-26T18:00:00Z" };

describe("career-fit presentation", () => {
  it("does not report a zero estimate from a gap projection without skill evidence", () => {
    expect(supportedGap(gap)).toBeUndefined();
  });
  it("preserves a genuinely recorded level zero", () => {
    expect(supportedGap(gap, state)).toBe(3);
  });
  it("hides a gap based on a different current level", () => {
    expect(supportedGap(gap, { ...state, level: 1 })).toBeUndefined();
  });
  it("uses the requested localized name and falls back when it is absent", () => {
    expect(localized({ ar: "التواصل", en: "Communication" }, "ar")).toBe("التواصل");
    expect(localized({ ar: " ", en: "Communication" }, "ar")).toBe("Communication");
  });
  it("rejects an ID containing path or query syntax", () => {
    expect(isId(skillId)).toBe(true);
    expect(isId(`${skillId}?runId=other`)).toBe(false);
    expect(isId(`${skillId}/steps`)).toBe(false);
  });
});

describe("positionIn", () => {
  const step = (id: string, position: number) => ({ id, position, prompt: id, options: [] });
  const steps = [step("c", 3), step("a", 1), step("b", 2)];
  const answer = (result: Record<string, unknown>, createdAt = "2027-01-01T00:00:00Z") => ({
    id: createdAt,
    stepId: "a",
    stepKey: "a",
    createdAt,
    result,
  });
  it("starts at the lowest position", () => {
    expect(positionIn(steps, [])).toEqual({ kind: "step", step: steps[1] });
  });
  it("follows the branch the server named", () => {
    expect(positionIn(steps, [answer({ nextStepId: "c" })])).toEqual({
      kind: "step",
      step: steps[0],
    });
  });
  it("ends on a terminal decision", () => {
    expect(positionIn(steps, [answer({ terminal: true })])).toEqual({ kind: "finished" });
  });
  it("does not guess when the next step is not named", () => {
    expect(positionIn(steps, [answer({ accepted: true })])).toEqual({ kind: "unknown" });
  });
});
