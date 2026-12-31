import "server-only";
import { readPublic, readSession } from "@/shared/api/read.server";
import type { components } from "@/shared/api/schema";

type Schema = components["schemas"];

export const getEvidence = () => readSession<Schema["EvidenceList"]>("/v1/me/evidence");
export const getSkillState = () => readSession<Schema["SkillStateList"]>("/v1/me/skill-state");
export const getProfile = () => readSession<Schema["StudentProfile"]>("/v1/me/student-profile");

/** The public profile is readable without a session, like the catalogue. */
export const getPublicProfile = (handle: string) =>
  readPublic<Schema["ProofProfile"]>(`/v1/profiles/${encodeURIComponent(handle)}`);
