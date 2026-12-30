"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { addTopicNote, updateTopicProgress, type TopicStatus } from "@/shared/api/learning";
import { useRouter } from "@/shared/i18n/navigation";
import { Button, Textarea } from "@/shared/ui";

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
  status: TopicStatus | null;
  version: string | null;
}) {
  const t = useTranslations("learn");
  const router = useRouter();
  const [busy, setBusy] = useState<TopicStatus | "note" | null>(null);
  const [error, setError] = useState("");
  const [note, setNote] = useState("");
  const [saved, setSaved] = useState(false);

  const move = async (next: TopicStatus) => {
    if (!version) return;
    setBusy(next);
    setError("");
    const result = await updateTopicProgress(roadmapId, topicId, { status: next }, version);
    setBusy(null);
    if (!result.ok) {
      setError(result.reason === "conflict" ? t("conflict") : t("updateFailed"));
      return;
    }
    router.refresh();
  };

  const saveNote = async () => {
    const body = note.trim();
    if (!body) return;
    setBusy("note");
    setError("");
    setSaved(false);
    const ok = await addTopicNote(topicId, body);
    setBusy(null);
    if (!ok) {
      setError(t("noteFailed"));
      return;
    }
    setNote("");
    setSaved(true);
  };

  return (
    <div className="space-y-6">
      <div className="space-y-2">
        <p className="text-sm font-bold">{t("statusLabel")}</p>
        <div className="flex flex-wrap gap-2">
          {STATUSES.map((option) => {
            const on = (status ?? "todo") === option;
            return (
              <Button
                key={option}
                type="button"
                size="sm"
                variant={on ? "primary" : "secondary"}
                loading={busy === option}
                disabled={!version || (busy !== null && busy !== option)}
                onClick={() => move(option)}
              >
                {t(`status_${option}`)}
              </Button>
            );
          })}
        </div>
        {!version && <p className="nex-help">{t("startFirst")}</p>}
      </div>

      <div className="space-y-2">
        <Textarea
          label={t("noteLabel")}
          help={t("noteHelp")}
          name="note"
          rows={3}
          maxLength={1000}
          value={note}
          onChange={(e) => setNote(e.target.value)}
        />
        <Button type="button" size="sm" variant="secondary" loading={busy === "note"} onClick={saveNote}>
          {t("saveNote")}
        </Button>
        {saved && (
          <p className="nex-help" role="status">
            {t("noteSaved")}
          </p>
        )}
      </div>

      {error && (
        <p className="nex-error" role="alert">
          {error}
        </p>
      )}
    </div>
  );
}
