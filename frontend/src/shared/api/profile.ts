import { send } from "./result";
import { api } from "./client";
import type { components } from "./schema";

export type StudentProfile = components["schemas"]["StudentProfile"];
export type StudentProfileInput = components["schemas"]["StudentProfileInput"];
export type Goal = NonNullable<StudentProfile["goal"]>;
export type Track = components["schemas"]["Track"];
export type JobRole = components["schemas"]["JobRole"];

/** The profile plus the ETag a PUT must echo back as If-Match. */
export type ProfileSnapshot = { profile: StudentProfile; etag: string };

const WEAK = /^W\//;

/** Same shape as the backend header, so the first write of a new profile
 *  sends `"0"` and every later one sends the version it read. */
function etagOf(res: Response, fallbackVersion: number): string {
  const raw = res.headers.get("etag");
  return raw ? raw.replace(WEAK, "") : `"${fallbackVersion}"`;
}

export async function fetchStudentProfile(): Promise<ProfileSnapshot | null> {
  const { data, response } = await api.GET("/v1/me/student-profile");
  if (!response.ok || !data) return null;
  return { profile: data, etag: etagOf(response, data.version) };
}

export type SaveResult =
  | { ok: true; snapshot: ProfileSnapshot }
  | { ok: false; reason: "conflict" | "failed" };

export async function saveStudentProfile(
  input: StudentProfileInput,
  etag: string,
): Promise<SaveResult> {
  const { data, response } = await api.PUT("/v1/me/student-profile", {
    params: { header: { "If-Match": etag } },
    body: input,
  });
  if (response.status === 412) return { ok: false, reason: "conflict" };
  if (!response.ok || !data) return { ok: false, reason: "failed" };
  return { ok: true, snapshot: { profile: data, etag: etagOf(response, data.version) } };
}

export async function fetchTracks(): Promise<Track[]> {
  const { data } = await api.GET("/v1/tracks");
  return data?.items ?? [];
}

export async function fetchJobRoles(trackId?: string): Promise<JobRole[]> {
  const { data } = await api.GET("/v1/job-roles", {
    params: { query: trackId ? { trackId } : {} },
  });
  return data?.items ?? [];
}

/** A localized field from the contract (`{ ar, en }`). */
export function localized(
  value: components["schemas"]["LocalizedText"] | undefined,
  locale: string,
): string {
  if (!value) return "";
  const bag = value as unknown as Record<string, string | undefined>;
  return bag[locale] ?? bag.en ?? bag.ar ?? "";
}

export type Visibility = components["schemas"]["ProfileSettings"]["visibility"];

export const setProfileVisibility = (visibility: Visibility) =>
  send(() => api.PATCH("/v1/me/profile-visibility", { body: { visibility } }));
