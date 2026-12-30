"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { useRouter } from "@/shared/i18n/navigation";
import { api } from "@/shared/api/client";
import { Button, ChoiceGroup, Textarea } from "@/shared/ui";

type Score = { criterionKey: string; score: number };
type Verdict = "verified" | "needs_revision";

/** A reviewer must submit explicitly: nothing here fires on unmount or navigation. */
export function ReviewForm({
  submissionId,
  rubricId,
  criteria,
}: {
  submissionId: string;
  rubricId: string;
  criteria: { key: string; label: string; levels: { score: number; label: string }[] }[];
}) {
  const t = useTranslations("review");
  const router = useRouter();
  const [scores, setScores] = useState<Record<string, number>>(() =>
    Object.fromEntries(criteria.map((criterion) => [criterion.key, criterion.levels[0]?.score ?? 0])),
  );
  const [verdict, setVerdict] = useState<Verdict>("verified");
  const [feedback, setFeedback] = useState("");
  const [state, setState] = useState<"idle" | "busy" | "done" | "conflict" | "failed">("idle");

  const submit = async () => {
    setState("busy");
    const body = {
      rubricId,
      scores: Object.entries(scores).map(([criterionKey, score]): Score => ({ criterionKey, score })),
      verdict,
      ...(feedback.trim() ? { feedback: feedback.trim() } : {}),
    };
    const { response } = await api.POST("/v1/submissions/{id}/reviews", {
      params: {
        path: { id: submissionId },
        header: { "Idempotency-Key": crypto.randomUUID() },
      },
      body,
    });
    if (response.ok) {
      setState("done");
      router.refresh();
    } else setState(response.status === 409 ? "conflict" : "failed");
  };

  return (
    <form
      className="grid gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        void submit();
      }}
    >
      {criteria.map((criterion) => (
        <ChoiceGroup
          key={criterion.key}
          legend={criterion.label}
          options={criterion.levels.map((level) => ({
            value: String(level.score),
            label: level.label,
          }))}
          value={String(scores[criterion.key] ?? 0)}
          onChange={(next) => setScores((current) => ({ ...current, [criterion.key]: Number(next) }))}
        />
      ))}
      <ChoiceGroup
        legend={t("verdict")}
        options={[
          { value: "verified", label: t("verified") },
          { value: "needs_revision", label: t("needsRevision") },
        ]}
        value={verdict}
        onChange={(next) => setVerdict(next as Verdict)}
      />
      <Textarea
        label={t("feedback")}
        help={t("feedbackHelp")}
        rows={4}
        maxLength={4000}
        value={feedback}
        onChange={(event) => setFeedback(event.target.value)}
      />
      <div className="grid justify-items-start gap-2">
        <Button type="submit" loading={state === "busy"}>
          {t("submitReview")}
        </Button>
        {state === "done" && <p className="nex-help" role="status">{t("reviewSaved")}</p>}
        {state === "conflict" && <p className="nex-error" role="status">{t("reviewConflict")}</p>}
        {state === "failed" && <p className="nex-error" role="status">{t("reviewFailed")}</p>}
      </div>
    </form>
  );
}
