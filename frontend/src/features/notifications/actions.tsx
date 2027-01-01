"use client";

import { useCallback } from "react";
import { useTranslations } from "next-intl";
import { useQueryClient } from "@tanstack/react-query";
import { markReadUpTo } from "@/shared/api/notifications";
import { useRouter } from "@/shared/i18n/navigation";
import { useMutation } from "@/shared/lib/use-mutation";
import { Button, WriteError } from "@/shared/ui";
import { UNREAD_KEY } from "./unread";

/** Reading is a cursor on the server, so this covers everything up to `upToSeq`. */
export function MarkAllRead({ upToSeq }: { upToSeq: number }) {
  const t = useTranslations("notifications");
  const router = useRouter();
  const queries = useQueryClient();
  const { run, pending, failure, code } = useMutation(useCallback((seq: number) => markReadUpTo(seq), []));

  async function markRead() {
    const result = await run(upToSeq);
    if (!result?.ok) return;
    await queries.invalidateQueries({ queryKey: UNREAD_KEY });
    router.refresh();
  }

  return (
    <div className="grid justify-items-start gap-2">
      <Button size="sm" variant="secondary" loading={pending} onClick={markRead}>
        {t("markAllRead")}
      </Button>
      <WriteError failure={failure} code={code} />
    </div>
  );
}
