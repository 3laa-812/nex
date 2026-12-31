"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { setProfileVisibility, type Visibility } from "@/shared/api/profile";
import { Link } from "@/shared/i18n/navigation";
import { useMutation } from "@/shared/lib/use-mutation";
import { Button, RadioCards, WriteError } from "@/shared/ui";

const OPTIONS = ["private", "link", "public"] as const;

/**
 * The API cannot read the current setting yet, so nothing is preselected and
 * only the value just saved is stated.
 */
export function VisibilityForm({ handle }: { handle: string | null }) {
  const t = useTranslations("evidence");
  const [choice, setChoice] = useState<Visibility | null>(null);
  const [saved, setSaved] = useState<Visibility | null>(null);
  const { run, pending, failure, code } = useMutation(
    useCallback((value: Visibility) => setProfileVisibility(value), []),
  );
  return (
    <form
      className="grid justify-items-start gap-3"
      onSubmit={async (event) => {
        event.preventDefault();
        if (!choice) return;
        const result = await run(choice);
        if (result?.ok) setSaved(result.value.visibility);
      }}
    >
      <RadioCards
        legend={t("visibilityLegend")}
        options={OPTIONS.map((value) => ({
          value,
          label: t(`visibility_${value}`),
          description: t(`visibility_${value}Hint`),
        }))}
        value={choice}
        onChange={setChoice}
      />
      <Button type="submit" size="sm" loading={pending} disabled={!choice}>
        {t("saveVisibility")}
      </Button>
      {saved && (
        <p className="nex-help" role="status">
          {t("visibilitySaved", { value: t(`visibility_${saved}`) })}
        </p>
      )}
      {saved && saved !== "private" && handle && (
        <Link href={`/u/${handle}`} className="underline">
          {t("openPublic")}
        </Link>
      )}
      {!handle && <p className="nex-help">{t("needHandle")}</p>}
      <WriteError failure={failure} code={code} />
    </form>
  );
}
