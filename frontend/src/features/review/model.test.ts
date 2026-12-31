import { describe, expect, it } from "vitest";
import { verdictOf, type Criterion } from "./model";

const criterion = (key: string, weight: number): Criterion => ({ key, label: key, weight, levels: [] });
const rubric = [criterion("a", 4), criterion("b", 1)];

describe("verdictOf", () => {
  it("waits until every criterion is scored", () => {
    expect(verdictOf(rubric, { a: 3 })).toBeNull();
    expect(verdictOf([], {})).toBeNull();
  });
  it("verifies from a weighted average of 2", () => {
    expect(verdictOf(rubric, { a: 2, b: 2 })).toBe("verified");
    expect(verdictOf(rubric, { a: 2, b: 1 })).toBe("needs_revision");
    expect(verdictOf(rubric, { a: 3, b: 0 })).toBe("verified");
  });
  it("needs revision when a heavy criterion scores 0, whatever the average", () => {
    expect(verdictOf([criterion("a", 4), criterion("b", 20)], { a: 0, b: 3 })).toBe("needs_revision");
  });
});
