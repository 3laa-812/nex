import { api } from "./client";
import type { components } from "./schema";

export type Mission = components["schemas"]["Mission"];
export type MissionSummary = components["schemas"]["MissionSummary"];
export type MissionEnrollment = components["schemas"]["MissionEnrollment"];
export type Team = components["schemas"]["Team"];
export type Submission = components["schemas"]["Submission"];
export type ProcessLogEntry = components["schemas"]["ProcessLogEntry"];
export type ProcessKind = components["schemas"]["ProcessLogRequest"]["kind"];

export type WriteResult<T> =
  | { ok: true; value: T }
  | { ok: false; reason: "conflict" | "failed" };

const wrap = <T,>(response: Response, data: T | undefined): WriteResult<T> => {
  if (response.status === 409) return { ok: false, reason: "conflict" };
  if (!response.ok || !data) return { ok: false, reason: "failed" };
  return { ok: true, value: data };
};

/** Idempotent by contract: the same key replays the first enrollment. */
export async function enroll(missionId: string): Promise<WriteResult<MissionEnrollment>> {
  const { data, response } = await api.POST("/v1/missions/{id}/enrollments", {
    params: { path: { id: missionId }, header: { "Idempotency-Key": crypto.randomUUID() } },
  });
  return wrap(response, data);
}

export async function createTeam(missionId: string, name: string): Promise<WriteResult<Team>> {
  const { data, response } = await api.POST("/v1/missions/{id}/teams", {
    params: { path: { id: missionId }, header: { "Idempotency-Key": crypto.randomUUID() } },
    body: { name },
  });
  return wrap(response, data);
}

export async function leaveTeam(teamId: string): Promise<WriteResult<Team>> {
  const { data, response } = await api.DELETE("/v1/teams/{id}/members/me", {
    params: { path: { id: teamId } },
  });
  return wrap(response, data);
}

/** One process-log entry; clientId makes a retry safe and replays the first write. */
export async function appendProcessLog(
  submissionId: string,
  kind: ProcessKind,
  text: string,
): Promise<WriteResult<ProcessLogEntry>> {
  const { data, response } = await api.POST("/v1/submissions/{id}/process-log", {
    params: {
      path: { id: submissionId },
      header: { "Idempotency-Key": crypto.randomUUID() },
    },
    body: { clientId: crypto.randomUUID(), kind, body: { text } },
  });
  return wrap(response, data);
}

export async function resubmit(submissionId: string): Promise<WriteResult<Submission>> {
  const { data, response } = await api.POST("/v1/submissions/{id}/resubmit", {
    params: { path: { id: submissionId } },
  });
  return wrap(response, data);
}
