"use client";

import { useTranslations } from "next-intl";
import { ChoiceGroup } from "@/shared/ui";
import { YEAR_CHOICES, type YearChoice } from "../model";

/** The five answers to "Where are you now?" as a single-choice pill group. */
export function YearPills({
  legend,
  value,
  onChange,
}: {
  legend: string;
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
    <ChoiceGroup
      legend={legend}
      value={value}
      onChange={onChange}
      options={YEAR_CHOICES.map((choice) => ({ value: choice, label: label[choice] }))}
    />
  );
}
