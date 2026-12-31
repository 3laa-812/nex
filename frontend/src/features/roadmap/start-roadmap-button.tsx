"use client";

import { useCallback } from "react";
import { useTranslations } from "next-intl";
import { startRoadmap } from "@/shared/api/learning";
import { useRouter } from "@/shared/i18n/navigation";
import { useMutation } from "@/shared/lib/use-mutation";
import { Button, WriteError } from "@/shared/ui";

/** Starts a published roadmap, then re-renders the server page. */
export function StartRoadmapButton({ roadmapId }: { roadmapId: string }) {
  const t = useTranslations("learn");
  const router = useRouter();
  const { run, pending, failure, code } = useMutation(useCallback((id: string) => startRoadmap(id), []));

  const start = async () => {
    if ((await run(roadmapId))?.ok) router.refresh();
  };

  return (
    <span className="inline-flex flex-col gap-1">
      <Button type="button" size="sm" loading={pending} onClick={start}>
        {pending ? t("starting") : t("start")}
      </Button>
      <WriteError failure={failure} code={code} />
    </span>
  );
}
