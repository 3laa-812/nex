import type { components } from "@/shared/api/schema";

/** A localized field from the contract (`{ ar, en }`), in the reader's locale. */
export function localized(
  value: components["schemas"]["LocalizedText"] | undefined | null,
  locale: string,
): string {
  if (!value) return "";
  const bag = value as unknown as Record<string, string | undefined>;
  return bag[locale] ?? bag.en ?? bag.ar ?? "";
}
