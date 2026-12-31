import { api } from "./client";
import { send } from "./result";
import type { components } from "./schema";

export type Mission = components["schemas"]["Mission"];
export type Submission = components["schemas"]["Submission"];
export type ProcessKind = components["schemas"]["ProcessLogRequest"]["kind"];
export type NewSubmission = components["schemas"]["CreateSubmissionRequest"];

const keyed = (key: string) => ({ "Idempotency-Key": key });

export const enroll = (missionId: string, key: string) =>
  send(() =>
    api.POST("/v1/missions/{id}/enrollments", {
      params: { path: { id: missionId }, header: keyed(key) },
    }),
  );

export const createTeam = (missionId: string, name: string, key: string) =>
  send(() =>
    api.POST("/v1/missions/{id}/teams", {
      params: { path: { id: missionId }, header: keyed(key) },
      body: { name },
    }),
  );

export const joinTeam = (teamId: string, key: string) =>
  send(() =>
    api.POST("/v1/teams/{id}/join", {
      params: { path: { id: teamId }, header: keyed(key) },
    }),
  );

export const leaveTeam = (teamId: string) =>
  send(() => api.DELETE("/v1/teams/{id}/members/me", { params: { path: { id: teamId } } }));

/** One process-log entry. The key doubles as clientId, so a retry is replayed. */
export const appendProcessLog = (
  submissionId: string,
  kind: ProcessKind,
  text: string,
  key: string,
) =>
  send(() =>
    api.POST("/v1/submissions/{id}/process-log", {
      params: { path: { id: submissionId }, header: keyed(key) },
      body: { clientId: key, kind, body: { text } },
    }),
  );

export const createSubmission = (body: NewSubmission, key: string) =>
  send(() => api.POST("/v1/submissions", { params: { header: keyed(key) }, body }));

export const resubmit = (submissionId: string) =>
  send(() => api.POST("/v1/submissions/{id}/resubmit", { params: { path: { id: submissionId } } }));
