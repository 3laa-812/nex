import "server-only";
import { readSession } from "@/shared/api/read.server";
import type { components } from "@/shared/api/schema";
import { filterQuery, type MissionFilters } from "./model";

type Schema = components["schemas"];

export const listMissions = (filters: MissionFilters) => {
  const query = filterQuery(filters);
  return readSession<Schema["MissionList"]>(`/v1/missions${query ? `?${query}` : ""}`);
};
export const getMission = (id: string) => readSession<Schema["Mission"]>(`/v1/missions/${id}`);
export const getSubmission = (id: string) => readSession<Schema["Submission"]>(`/v1/submissions/${id}`);
export const getProcessLog = (id: string) =>
  readSession<Schema["ProcessLogList"]>(`/v1/submissions/${id}/process-log`);
