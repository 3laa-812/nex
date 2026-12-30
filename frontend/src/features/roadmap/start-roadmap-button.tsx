"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { startRoadmap } from "@/shared/api/learning";
import { useRouter } from "@/shared/i18n/navigation";
import { Button } from "@/shared/ui";

/** Starts a published roadmap, then re-renders the server page. */
export function StartRoadmapButton({ roadmapId }: { roadmapId: string }) {
  const t = useTranslations("learn");
  const router = useRouter();
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);

  const start = async () => {
    setBusy(true);
    setFailed(false);
    const ok = await startRoadmap(roadmapId);
    setBusy(false);
    if (!ok) {
      setFailed(true);
      return;
    }
    router.refresh();
  };

  return (
    <span className="inline-flex flex-col gap-1">
      <Button type="button" size="sm" loading={busy} onClick={start}>
        {busy ? t("starting") : t("start")}
      </Button>
      {failed && (
        <span className="nex-error" role="alert">
          {t("startFailed")}
        </span>
      )}
    </span>
  );
}
