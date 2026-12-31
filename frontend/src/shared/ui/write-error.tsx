"use client";

import { useTranslations } from "next-intl";
import type { WriteFailure } from "@/shared/api/result";

type Key = Parameters<ReturnType<typeof useTranslations<"write">>>[0];

/** Says why a write did not happen, using the backend's problem code when known. */
export function WriteError({ failure, code }: { failure: WriteFailure | null; code?: string }) {
  const t = useTranslations("write");
  if (!failure) return null;
  const specific = code ? `code_${code}` : null;
  return (
    <p className="nex-error" role="alert">
      {specific && t.has(specific as Key) ? t(specific as Key) : t(failure)}
    </p>
  );
}
