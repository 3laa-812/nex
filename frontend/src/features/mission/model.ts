export const isId = (value: string): boolean =>
  /^[\da-f]{8}-[\da-f]{4}-[\da-f]{4}-[\da-f]{4}-[\da-f]{12}$/i.test(value);

/** The catalogue filters the contract actually accepts. */
export type MissionFilters = { trackId?: string; skillId?: string };

export function filtersFrom(params: Record<string, string | string[] | undefined>): MissionFilters {
  const one = (value: string | string[] | undefined) =>
    typeof value === "string" && isId(value) ? value : undefined;
  return { trackId: one(params.trackId), skillId: one(params.skillId) };
}

export const filterQuery = ({ trackId, skillId }: MissionFilters) => {
  const query = new URLSearchParams();
  if (trackId) query.set("trackId", trackId);
  if (skillId) query.set("skillId", skillId);
  return query.toString();
};

/** Difficulty is a 1-5 level in the contract, never a word we invent. */
export const difficultyLevel = (value: number) => (value >= 1 && value <= 5 ? value : null);

export const DELIVERABLE_TYPES = ["repo", "document", "demo", "file"] as const;
export const PROCESS_KINDS = ["decision", "attempt", "blocker", "note", "tradeoff"] as const;

export type ProcessKind = (typeof PROCESS_KINDS)[number];

/** Submission states the contract can return, mapped to their copy keys. */
export const SUBMISSION_STATE_KEYS = {
  draft: "state_draft",
  submitted: "state_submitted",
  in_review: "state_in_review",
  verified: "state_verified",
  needs_revision: "state_needs_revision",
} as const;

export const submissionStateKey = (state: string) =>
  SUBMISSION_STATE_KEYS[state as keyof typeof SUBMISSION_STATE_KEYS] ?? "state_submitted";

export type DeliverableType = (typeof DELIVERABLE_TYPES)[number];

const TYPE_KEY = {
  repo: "type_repo",
  document: "type_document",
  demo: "type_demo",
  file: "type_file",
} as const;

export const typeKeyOf = (type: DeliverableType) => TYPE_KEY[type];

/** Deliverable keys that are also a known type can be labelled without a mission read. */
export const deliverableTypeKey = (value: string) =>
  (DELIVERABLE_TYPES as readonly string[]).includes(value) ? TYPE_KEY[value as DeliverableType] : null;
