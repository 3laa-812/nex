import type { components } from "@/shared/api/schema";

type Schema = components["schemas"];

export const isId = (value: string): boolean =>
  /^[\da-f]{8}-[\da-f]{4}-[\da-f]{4}-[\da-f]{4}-[\da-f]{12}$/i.test(value);

export const localized = (value: Schema["LocalizedText"], locale: string) =>
  locale === "ar" ? value.ar?.trim() || value.en : value.en?.trim() || value.ar;

export function supportedGap(item: Schema["GapItem"], state?: Schema["SkillState"]) {
  // A projection may use zero for missing evidence or predate skill state.
  return state?.level === item.currentLevel ? item.gap : undefined;
}
