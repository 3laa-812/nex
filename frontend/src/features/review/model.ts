import type { Verdict } from "@/shared/api/review";

export type Criterion = {
  key: string;
  label: string;
  weight: number;
  levels: { score: number; label: string }[];
};

export type Scores = Readonly<Record<string, number>>;

export const isComplete = (criteria: readonly Criterion[], scores: Scores) =>
  criteria.length > 0 && criteria.every((criterion) => scores[criterion.key] !== undefined);

/**
 * The same rule as the backend (verify/domain ValidateReview), which rejects
 * any other verdict: needs revision when the weighted average is under 2 or a
 * criterion of weight 4 or more scored 0.
 */
export function verdictOf(criteria: readonly Criterion[], scores: Scores): Verdict | null {
  if (!isComplete(criteria, scores)) return null;
  let weighted = 0;
  let total = 0;
  let blocked = false;
  for (const { key, weight } of criteria) {
    const score = scores[key];
    weighted += score * weight;
    total += weight;
    if (weight >= 4 && score === 0) blocked = true;
  }
  if (total <= 0) return null;
  return blocked || weighted / total < 2 ? "needs_revision" : "verified";
}
