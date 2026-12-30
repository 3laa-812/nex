import { describe, expect, it } from "vitest";
import { difficultyLevel, filterQuery, filtersFrom, isId } from "./model";

const id = "00000000-0000-7000-8000-000000000001";

describe("filtersFrom", () => {
  it("keeps the two filters the contract accepts", () => {
    expect(filtersFrom({ trackId: id, skillId: id })).toEqual({ trackId: id, skillId: id });
  });
  it("drops anything that is not a uuid, so a bad link cannot reach the API", () => {
    expect(filtersFrom({ trackId: "nope", skillId: ["x", id] })).toEqual({});
  });
  it("round-trips through the query string", () => {
    expect(filterQuery({ trackId: id })).toBe(`trackId=${id}`);
    expect(filterQuery({})).toBe("");
  });
});

describe("difficultyLevel", () => {
  it("accepts only the 1-5 scale and never invents a level", () => {
    expect(difficultyLevel(3)).toBe(3);
    expect(difficultyLevel(0)).toBeNull();
    expect(difficultyLevel(9)).toBeNull();
  });
});

describe("isId", () => {
  it("rejects a path segment that is not a uuid", () => {
    expect(isId(id)).toBe(true);
    expect(isId("mission-1")).toBe(false);
  });
});
