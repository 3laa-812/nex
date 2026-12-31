import { MAX_SUBMISSION_BYTES } from "@/shared/api/upload";
import type { NewSubmission } from "@/shared/api/mission";

/** Mirrors the backend rules (mission/domain ValidateSubmission) so the student hears first. */

export type Deliverable = { key: string; type: "repo" | "document" | "demo" | "file"; required: boolean };
export type Attached = { uploadId: string; deliverableKey: string; name: string; size: number };
export type Draft = { summary: string; repoUrl: string; commitSha: string; files: readonly Attached[] };

export type Errors = {
  repoUrl?: "repoRequired" | "repoHost";
  commitSha?: "shaRequired" | "shaFormat";
  files?: "tooLarge";
  /** Keys of required deliverables with no upload. */
  missing: string[];
};

const HOSTS = new Set(["github.com", "gitlab.com", "bitbucket.org"]);

export function isAllowedRepo(value: string): boolean {
  try {
    const url = new URL(value);
    return (url.protocol === "https:" || url.protocol === "http:") && HOSTS.has(url.hostname);
  } catch {
    return false;
  }
}

export const isCommitSha = (value: string) => /^[0-9a-f]{7,40}$/i.test(value);

export function validateDraft(deliverables: readonly Deliverable[], draft: Draft): Errors {
  const repoUrl = draft.repoUrl.trim();
  const commitSha = draft.commitSha.trim();
  const needsRepo = deliverables.some((d) => d.type === "repo" && d.required);
  const attached = new Set(draft.files.map((file) => file.deliverableKey));
  const errors: Errors = {
    missing: deliverables
      .filter((d) => d.required && d.type !== "repo" && !attached.has(d.key))
      .map((d) => d.key),
  };
  if (repoUrl && !isAllowedRepo(repoUrl)) errors.repoUrl = "repoHost";
  else if (!repoUrl && needsRepo) errors.repoUrl = "repoRequired";
  if (commitSha && !isCommitSha(commitSha)) errors.commitSha = "shaFormat";
  else if (!commitSha && needsRepo) errors.commitSha = "shaRequired";
  if (draft.files.reduce((sum, file) => sum + file.size, 0) > MAX_SUBMISSION_BYTES) errors.files = "tooLarge";
  return errors;
}

export const isValid = (errors: Errors) =>
  !errors.repoUrl && !errors.commitSha && !errors.files && errors.missing.length === 0;

export function toSubmission(missionId: string, draft: Draft): NewSubmission {
  const optional = (value: string) => value.trim() || undefined;
  return {
    missionId,
    summary: optional(draft.summary),
    repoUrl: optional(draft.repoUrl),
    commitSha: optional(draft.commitSha),
    artifacts: draft.files.map(({ uploadId, deliverableKey }) => ({ uploadId, deliverableKey })),
  };
}
