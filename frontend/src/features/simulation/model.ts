import type { components } from "@/shared/api/schema";

type Schema = components["schemas"];

export { isId } from "@/shared/lib/ids";

export const localized = (value: Schema["LocalizedText"], locale: string) =>
  locale === "ar" ? value.ar?.trim() || value.en : value.en?.trim() || value.ar;

export function supportedGap(item: Schema["GapItem"], state?: Schema["SkillState"]) {
  // A projection may use zero for missing evidence or predate skill state.
  return state?.level === item.currentLevel ? item.gap : undefined;
}

export type Position =
  | { kind: "step"; step: Schema["SimulationStep"] }
  | { kind: "finished" }
  /** A decision was recorded but the server did not say what follows it. */
  | { kind: "unknown" };

/**
 * Where a run stands. Scripts branch, so the next step is whatever the server
 * named after the last decision, never simply the next position.
 */
export function positionIn(
  steps: readonly Schema["SimulationStep"][],
  answered: readonly Schema["SimulationRunStep"][],
): Position {
  if (answered.length === 0) {
    const first = [...steps].sort((a, b) => a.position - b.position)[0];
    return first ? { kind: "step", step: first } : { kind: "unknown" };
  }
  const last = [...answered].sort((a, b) => a.createdAt.localeCompare(b.createdAt)).at(-1)!;
  if (last.result?.terminal === true) return { kind: "finished" };
  const next = steps.find((step) => step.id === last.result?.nextStepId);
  return next ? { kind: "step", step: next } : { kind: "unknown" };
}
