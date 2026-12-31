import { describe, expect, it } from "vitest";
import { isAllowedRepo, isValid, toSubmission, validateDraft, type Deliverable, type Draft } from "./submit-rules";

const deliverables: Deliverable[] = [
  { key: "code", type: "repo", required: true },
  { key: "report", type: "document", required: true },
];
const draft: Draft = {
  summary: " done ",
  repoUrl: "https://github.com/a/b",
  commitSha: "abc1234",
  files: [{ uploadId: "u", deliverableKey: "report", name: "r.pdf", size: 10 }],
};

describe("validateDraft", () => {
  it("accepts a complete draft", () => {
    expect(isValid(validateDraft(deliverables, draft))).toBe(true);
  });
  it("names what is missing", () => {
    const errors = validateDraft(deliverables, { summary: "", repoUrl: "", commitSha: "", files: [] });
    expect(errors).toEqual({ repoUrl: "repoRequired", commitSha: "shaRequired", missing: ["report"] });
  });
  it("rejects hosts and shas the server rejects", () => {
    const errors = validateDraft(deliverables, { ...draft, repoUrl: "https://evil.test/a", commitSha: "xyz" });
    expect(errors.repoUrl).toBe("repoHost");
    expect(errors.commitSha).toBe("shaFormat");
    expect(isAllowedRepo("ftp://github.com/a")).toBe(false);
  });
  it("caps the total file size", () => {
    const big = { ...draft.files[0], size: 101 * 1024 * 1024 };
    expect(validateDraft(deliverables, { ...draft, files: [big] }).files).toBe("tooLarge");
  });
});

describe("toSubmission", () => {
  it("trims text and leaves out blanks", () => {
    expect(toSubmission("m", { ...draft, repoUrl: "  " })).toEqual({
      missionId: "m",
      summary: "done",
      repoUrl: undefined,
      commitSha: "abc1234",
      artifacts: [{ uploadId: "u", deliverableKey: "report" }],
    });
  });
});
