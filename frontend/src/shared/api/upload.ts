import { api } from "./client";
import { send, type WriteResult } from "./result";

/** The backend allowlist (platform/media/keys.go). */
export const UPLOAD_TYPES = [
  "application/pdf",
  "application/zip",
  "application/json",
  "image/gif",
  "image/jpeg",
  "image/png",
  "image/webp",
] as const;

/** All files of one submission together (mission domain MaxSubmissionBytes). */
export const MAX_SUBMISSION_BYTES = 100 * 1024 * 1024;

const BY_EXTENSION: Record<string, (typeof UPLOAD_TYPES)[number]> = {
  pdf: "application/pdf",
  zip: "application/zip",
  json: "application/json",
  gif: "image/gif",
  jpg: "image/jpeg",
  jpeg: "image/jpeg",
  png: "image/png",
  webp: "image/webp",
};

/** Browsers disagree on some MIME types (zip on Windows), so trust a known extension. */
export function uploadType(file: File): string | null {
  const byName = BY_EXTENSION[file.name.split(".").pop()?.toLowerCase() ?? ""];
  if (byName) return byName;
  return (UPLOAD_TYPES as readonly string[]).includes(file.type) ? file.type : null;
}

const fresh = () => ({ "Idempotency-Key": crypto.randomUUID() });
const POLL_MS = 1_500;
const MAX_POLLS = 40;

export type UploadFailure = "type" | "size" | "transfer" | "rejected" | "slow";
export type UploadOutcome =
  | { ok: true; uploadId: string }
  | { ok: false; reason: UploadFailure; write?: Extract<WriteResult<never>, { ok: false }> };

/**
 * Presign, PUT straight to storage, then wait for processing: a submission only
 * accepts uploads that are `available`. There is no status read, so completion
 * is asked again (it returns the current row and does not repeat the work).
 */
export async function uploadArtifact(
  file: File,
  { signal, pollMs = POLL_MS }: { signal?: AbortSignal; pollMs?: number } = {},
): Promise<UploadOutcome> {
  const contentType = uploadType(file);
  if (!contentType) return { ok: false, reason: "type" };
  if (file.size < 1 || file.size > MAX_SUBMISSION_BYTES) return { ok: false, reason: "size" };

  const presigned = await send(() =>
    api.POST("/v1/uploads/presign", {
      params: { header: fresh() },
      body: { kind: "mission_artifact", contentType, sizeBytes: file.size },
      signal,
    }),
  );
  if (!presigned.ok) return { ok: false, reason: "transfer", write: presigned };
  const { uploadId, url, method, headers } = presigned.value;

  try {
    const put = await fetch(url, { method, headers, body: file, signal });
    if (!put.ok) return { ok: false, reason: "transfer" };
  } catch {
    return { ok: false, reason: "transfer" };
  }

  for (let attempt = 0; attempt < MAX_POLLS; attempt += 1) {
    if (signal?.aborted) break;
    const object = await send(() =>
      api.POST("/v1/uploads/{id}/complete", {
        params: { path: { id: uploadId }, header: fresh() },
        signal,
      }),
    );
    if (!object.ok) {
      if (!object.unknown) return { ok: false, reason: "transfer", write: object };
    } else if (object.value.state === "available") {
      return { ok: true, uploadId };
    } else if (object.value.state !== "pending") {
      return { ok: false, reason: "rejected" };
    }
    await new Promise((resolve) => setTimeout(resolve, pollMs));
  }
  return { ok: false, reason: "slow" };
}
