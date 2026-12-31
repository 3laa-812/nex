import type { components } from "@/shared/api/schema";

type Schema = components["schemas"];

export const EVIDENCE_KINDS = ["mission", "mentor_review", "company_review", "simulation"] as const;
export type EvidenceKind = (typeof EVIDENCE_KINDS)[number];

export const CONFIDENCE = ["none", "low", "medium", "high"] as const;
export type Confidence = (typeof CONFIDENCE)[number];

/** The backend's level scale, 1 to 4. Never a percentage we invent. */
export const levelOf = (value: number) => (value >= 1 && value <= 4 ? value : null);

/** Newest first, and a superseded row stays visible with its replacement. */
export const newestFirst = (items: readonly Schema["Evidence"][]) =>
  [...items].sort((a, b) => Date.parse(b.occurredAt) - Date.parse(a.occurredAt));

export function countByKind(items: readonly Schema["Evidence"][]) {
  const counts = new Map<EvidenceKind, number>();
  for (const item of items) counts.set(item.kind, (counts.get(item.kind) ?? 0) + 1);
  return counts;
}

/** A handle is a path segment: 3 to 30 characters, as the backend allows. */
export const isHandle = (value: string) => /^[a-z0-9][a-z0-9-]{2,29}$/i.test(value);

/** The backend's 0..1 confidence in words. A bare percentage reads as a grade. */
export function confidenceWord(value: number | undefined) {
  if (!value || value <= 0) return "none";
  if (value < 0.4) return "low";
  return value < 0.75 ? "medium" : "high";
}

export const CONFIDENCE_KEY = {
  none: "confidence_none",
  low: "confidence_low",
  medium: "confidence_medium",
  high: "confidence_high",
} as const;

export const confidenceKey = (value: string) =>
  CONFIDENCE_KEY[value as keyof typeof CONFIDENCE_KEY] ?? "confidence_none";
