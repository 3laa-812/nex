"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { submitReview, type ReviewInput } from "@/shared/api/review";
import { useRouter } from "@/shared/i18n/navigation";
import { useMutation } from "@/shared/lib/use-mutation";
import { Banner, Button, RadioCards, Textarea, WriteError } from "@/shared/ui";
import { isComplete, verdictOf, type Criterion, type Scores } from "./model";

/**
 * A review is immutable, so nothing is preselected, the verdict follows from
 * the scores, and sending takes a second, explicit step.
 */
export function ReviewForm({
  submissionId,
  rubricId,
  criteria,
}: {
  submissionId: string;
  rubricId: string;
  criteria: Criterion[];
}) {
  const t = useTranslations("review");
  const router = useRouter();
  const [scores, setScores] = useState<Scores>({});
  const [feedback, setFeedback] = useState("");
  const [confirming, setConfirming] = useState(false);
  const [attempted, setAttempted] = useState(false);
  const { run, pending, done, failure, code } = useMutation(
    useCallback(
      (body: ReviewInput, key: string) => submitReview(submissionId, body, key),
      [submissionId],
    ),
  );

  const verdict = verdictOf(criteria, scores);
  const complete = isComplete(criteria, scores);
  const feedbackMissing = verdict === "needs_revision" && !feedback.trim();

  const send = async () => {
    if (!verdict || feedbackMissing) return;
    const result = await run({
      rubricId,
      scores: criteria.map(({ key }) => ({ criterionKey: key, score: scores[key] })),
      verdict,
      ...(feedback.trim() ? { feedback: feedback.trim() } : {}),
    });
    if (result?.ok) router.refresh();
    else setConfirming(false);
  };

  if (done) {
    return (
      <p className="nex-help" role="status">
        {t("reviewSaved")}
      </p>
    );
  }

  return (
    <form
      className="grid gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        setAttempted(true);
        if (complete && !feedbackMissing) setConfirming(true);
      }}
    >
      {criteria.map((criterion) => (
        <RadioCards
          key={criterion.key}
          legend={criterion.label}
          options={criterion.levels.map((level) => ({
            value: String(level.score),
            label: String(level.score),
            description: level.label,
          }))}
          value={scores[criterion.key] === undefined ? null : String(scores[criterion.key])}
          onChange={(next) => {
            setConfirming(false);
            setScores((current) => ({ ...current, [criterion.key]: Number(next) }));
          }}
        />
      ))}

      <p className="m-0 font-bold" role="status">
        {t("verdict")}: {verdict ? t(verdict === "verified" ? "verified" : "needsRevision") : t("verdictPending")}
      </p>

      <Textarea
        label={t("feedback")}
        help={verdict === "needs_revision" ? t("feedbackRequired") : t("feedbackHelp")}
        error={attempted && feedbackMissing ? t("feedbackRequired") : undefined}
        rows={4}
        maxLength={4000}
        value={feedback}
        onChange={(event) => {
          setConfirming(false);
          setFeedback(event.target.value);
        }}
      />

      {attempted && !complete && (
        <p className="nex-error" role="alert">
          {t("scoreAll")}
        </p>
      )}

      {confirming ? (
        <div className="grid justify-items-start gap-3">
          <Banner tone="warning">{t("confirmHint")}</Banner>
          <div className="flex flex-wrap gap-3">
            <Button type="button" loading={pending} onClick={send}>
              {t("confirmSend")}
            </Button>
            <Button type="button" variant="secondary" disabled={pending} onClick={() => setConfirming(false)}>
              {t("keepEditing")}
            </Button>
          </div>
        </div>
      ) : (
        <Button type="submit" className="justify-self-start">
          {t("submitReview")}
        </Button>
      )}
      <WriteError failure={failure} code={code} />
    </form>
  );
}
