import { api } from "./client";
import { send } from "./result";
import type { components } from "./schema";

export type ReviewInput = components["schemas"]["ReviewInput"];
export type Verdict = ReviewInput["verdict"];

export const submitReview = (submissionId: string, body: ReviewInput, key: string) =>
  send(() =>
    api.POST("/v1/submissions/{id}/reviews", {
      params: { path: { id: submissionId }, header: { "Idempotency-Key": key } },
      body,
    }),
  );
