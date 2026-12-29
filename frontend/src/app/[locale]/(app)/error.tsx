"use client";

import { useEffect } from "react";
import { useTranslations } from "next-intl";
import { Button, ErrorState } from "@/shared/ui";

// Catches a failing page and keeps the shell, so the user can still navigate.
export default function AppError({ error, retry }: { error: Error; retry: () => void }) {
  const t = useTranslations("shell");
  useEffect(() => {
    console.error(error);
  }, [error]);
  return (
    <main className="mx-auto w-full max-w-3xl flex-1 px-4 py-8">
      <ErrorState
        title={t("errorTitle")}
        text={t("errorText")}
        action={
          <Button size="sm" variant="secondary" onClick={() => retry()}>
            {t("retry")}
          </Button>
        }
      />
    </main>
  );
}
