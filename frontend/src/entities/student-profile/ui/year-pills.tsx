"use client";

import { useTranslations } from "next-intl";
import { YEAR_CHOICES, type YearChoice } from "../model";

/** The five answers to "Where are you now?" as a single-choice pill group. */
export function YearPills({
  value,
  onChange,
}: {
  value: YearChoice | null;
  onChange: (next: YearChoice) => void;
}) {
  const t = useTranslations("onboarding");
  const label: Record<YearChoice, string> = {
    "1": t("year1"),
    "2": t("year2"),
    "3": t("year3"),
    "4plus": t("year4plus"),
    graduated: t("graduated"),
  };
  return (
    <div role="group" className="flex flex-wrap gap-2">
      {YEAR_CHOICES.map((choice) => {
        const on = value === choice;
        return (
          <button
            key={choice}
            type="button"
            aria-pressed={on}
            onClick={() => onChange(choice)}
            className={`min-h-11 rounded-pill border-[length:var(--nex-border)] px-4 text-sm font-bold ${
              on ? "border-ink bg-ink text-on-ink" : "border-line bg-surface text-text"
            }`}
          >
            {label[choice]}
          </button>
        );
      })}
    </div>
  );
}
