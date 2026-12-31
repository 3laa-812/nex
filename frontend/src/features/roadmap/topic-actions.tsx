"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { addTopicNote, updateTopicProgress, type TopicStatus } from "@/shared/api/learning";
import { useRouter } from "@/shared/i18n/navigation";
import { useMutation } from "@/shared/lib/use-mutation";
import { Button, Textarea, WriteError } from "@/shared/ui";

const STATUSES: TopicStatus[] = ["todo", "doing", "done"];

/**
 * Status and note for one topic. The version read with the page goes back as
 * If-Match, so a second tab that already moved the topic gets a conflict
 * instead of silently overwriting it.
 */
export function TopicActions({
  roadmapId,
  topicId,
  status,
  version,
}: {
  roadmapId: string;
  topicId: string;
  status: TopicStatus;
  /** 0 before the first change; null when the roadmap is not started. */
  version: number | null;
}) {
  const t = useTranslations("learn");
  const router = useRouter();
  const [note, setNote] = useState("");
  const [moving, setMoving] = useState<TopicStatus | null>(null);

  const move = useMutation(
    useCallback(
      (next: { status: TopicStatus; version: number }) =>
        updateTopicProgress(roadmapId, topicId, next.status, next.version),
      [roadmapId, topicId],
    ),
  );
  const save = useMutation(
    useCallback((body: string, key: string) => addTopicNote(topicId, body, key), [topicId]),
  );

  const choose = async (next: TopicStatus) => {
    if (version === null || next === status) return;
    setMoving(next);
    const result = await move.run({ status: next, version });
    setMoving(null);
    // A conflict means this page is stale: reload it so the next try can work.
    if (result && (result.ok || result.reason === "conflict")) router.refresh();
  };

  const saveNote = async () => {
    const body = note.trim();
    if (body && (await save.run(body))?.ok) setNote("");
  };

  return (
    <div className="grid gap-6">
      <div className="grid gap-2">
        <p className="m-0 text-sm font-bold">{t("statusLabel")}</p>
        <div className="flex flex-wrap gap-2">
          {STATUSES.map((option) => (
            <Button
              key={option}
              type="button"
              size="sm"
              variant={status === option ? "primary" : "secondary"}
              aria-pressed={status === option}
              loading={moving === option}
              disabled={version === null || move.pending}
              onClick={() => choose(option)}
            >
              {t(`status_${option}`)}
            </Button>
          ))}
        </div>
        {version === null && <p className="nex-help">{t("startFirst")}</p>}
        <WriteError failure={move.failure} code={move.code} />
      </div>

      <div className="grid justify-items-start gap-2">
        <Textarea
          label={t("noteLabel")}
          help={t("noteHelp")}
          name="note"
          rows={3}
          maxLength={1000}
          value={note}
          onChange={(e) => setNote(e.target.value)}
        />
        <Button type="button" size="sm" variant="secondary" loading={save.pending} onClick={saveNote}>
          {t("saveNote")}
        </Button>
        {save.done && (
          <p className="nex-help" role="status">
            {t("noteSaved")}
          </p>
        )}
        <WriteError failure={save.failure} code={save.code} />
      </div>
    </div>
  );
}
