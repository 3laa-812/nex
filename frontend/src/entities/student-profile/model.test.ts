import { describe, expect, it } from "vitest";
import type { StudentProfile } from "@/shared/api/profile";
import { isComplete, toInput, yearChoice, yearPatch } from "./model";

const profile: StudentProfile = {
  userId: "00000000-0000-7000-8000-000000000001",
  university: null,
  faculty: "Computer science",
  studyYear: 3,
  graduationYear: null,
  goal: "internship",
  targetRoleId: null,
  weeklyHours: null,
  bio: null,
  links: [{ label: "GitHub", url: "https://example.com" }],
  trackInterest: [],
  onboardingDone: false,
  version: 2,
};

describe("yearChoice", () => {
  it("maps years 1 to 3 to their pill", () => {
    expect(yearChoice({ studyYear: 1, graduationYear: null })).toBe("1");
    expect(yearChoice({ studyYear: 3, graduationYear: null })).toBe("3");
  });
  it("collapses year 4 and above", () => {
    expect(yearChoice({ studyYear: 4, graduationYear: null })).toBe("4plus");
    expect(yearChoice({ studyYear: 7, graduationYear: null })).toBe("4plus");
  });
  it("reads a graduated profile", () => {
    expect(yearChoice({ studyYear: null, graduationYear: 2026 })).toBe("graduated");
  });
  it("is empty for a new profile", () => {
    expect(yearChoice({ studyYear: null, graduationYear: null })).toBeNull();
  });
});

describe("yearPatch", () => {
  it("keeps the graduation year only for a graduate", () => {
    expect(yearPatch("graduated", new Date("2026-12-25T00:00:00Z"))).toEqual({
      studyYear: null,
      graduationYear: 2026,
    });
    expect(yearPatch("2")).toEqual({ studyYear: 2, graduationYear: null });
  });
});

describe("toInput", () => {
  it("carries the fields the form does not show", () => {
    const input = toInput(profile, { goal: "job" });
    expect(input.links).toHaveLength(1);
    expect(input.faculty).toBe("Computer science");
    expect(input.goal).toBe("job");
    expect(input.onboardingDone).toBe(false);
  });
});

describe("isComplete", () => {
  it("needs a faculty, a goal and a track", () => {
    expect(isComplete({ ...profile, trackInterest: [] })).toBe(false);
    expect(isComplete({ ...profile, trackInterest: ["a"] })).toBe(true);
  });
});
