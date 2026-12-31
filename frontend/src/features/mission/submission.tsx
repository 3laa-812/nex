import { getLocale, getTranslations } from "next-intl/server";
import { requireSession } from "@/shared/auth/guards";
import { Link } from "@/shared/i18n/navigation";
import { formatDayTime } from "@/shared/lib/timezone";
import {
  Button,
  Card,
  Chip,
  EmptyState,
  PageHeader,
  PageShell,
  RetryState,
  StatusChip,
  VerifiedCoin,
} from "@/shared/ui";
import { ProcessLogForm, ResubmitButton } from "./actions";
import { getMission, getProcessLog, getSubmission } from "./data.server";
import { deliverableTypeKey, submissionStateKey, typeKeyOf } from "./model";

const base = "/missions";
const CHIP_STATUS = {
  draft: "in_progress",
  submitted: "in_review",
  in_review: "in_review",
  verified: "verified",
  needs_revision: "in_progress",
} as const;

export async function SubmissionPage({ submissionId }: { submissionId: string }) {
  const locale = await getLocale();
  const [me, t, submission] = await Promise.all([
    requireSession(locale),
    getTranslations("mission"),
    getSubmission(submissionId),
  ]);
  if (submission.kind !== "ok") {
    return (
      <PageShell narrow>
        {submission.kind === "error" ? (
          <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
        ) : (
          <EmptyState title={t("missingSubmission")} text={t("missingSubmissionHint")} />
        )}
      </PageShell>
    );
  }
  const value = submission.value;
  const [mission, log] = await Promise.all([getMission(value.missionId), getProcessLog(value.id)]);
  const entries = log.kind === "ok" ? log.value.items : [];
  const artifacts = value.artifacts ?? [];
  const deliverableTypes = new Map(
    mission.kind === "ok"
      ? mission.value.deliverables.map((item) => [item.key, item.type] as const)
      : [],
  );
  const artifactLabel = (key: string) => {
    const type = deliverableTypes.get(key);
    const messageKey = type ? typeKeyOf(type) : deliverableTypeKey(key);
    return messageKey ? t(messageKey) : key;
  };
  const when = (at: string) => formatDayTime(at, locale, me.timezone);
  return (
    <PageShell narrow>
      <PageHeader
        eyebrow={t("submissionEyebrow")}
        title={mission.kind === "ok" ? mission.value.title : t("submissionTitle")}
      >
        <p className="m-0 flex flex-wrap items-center gap-3 text-sm">
          <StatusChip status={CHIP_STATUS[value.state as keyof typeof CHIP_STATUS] ?? "in_review"}>
            {t(submissionStateKey(value.state))}
          </StatusChip>
          <span className="text-muted">{t("attemptValue", { attempt: value.attempt })}</span>
          {value.submittedAt && (
            <span className="text-muted">{t("submittedValue", { when: when(value.submittedAt) })}</span>
          )}
        </p>
        {value.state === "verified" && <VerifiedCoin label={t("state_verified")} />}
      </PageHeader>

      {value.state === "needs_revision" && (
        <Card tone="sun" className="grid justify-items-start gap-3">
          <h2 className="m-0 text-lg font-bold">{t("nextStep")}</h2>
          <p className="m-0 text-sm">{t("needsRevisionHint")}</p>
          <ResubmitButton submissionId={value.id} />
        </Card>
      )}

      <Card className="grid gap-3">
        <h2 className="m-0 text-lg font-bold">{t("submissionDetails")}</h2>
        {value.summary && <p className="text-sm">{value.summary}</p>}
        {value.repoUrl && (
          <p className="text-sm">
            <span className="text-muted">{t("repo")}: </span>
            <bdi>{value.repoUrl}</bdi>
          </p>
        )}
        {value.commitSha && (
          <p className="text-sm">
            <span className="text-muted">{t("commit")}: </span>
            <bdi>{value.commitSha}</bdi>
          </p>
        )}
        <h3 className="m-0 text-sm font-bold">{t("artifacts")}</h3>
        {artifacts.length === 0 ? (
          <p className="text-sm text-muted">{t("noArtifacts")}</p>
        ) : (
          <ul className="grid gap-1 text-sm">
            {artifacts.map((artifact, index) => (
              <li key={`${artifact.deliverableKey}-${artifact.uploadId}`}>
                <bdi>{artifactLabel(artifact.deliverableKey)}</bdi>
                <span className="text-muted"> · {t("fileNumber", { number: index + 1 })}</span>
              </li>
            ))}
          </ul>
        )}
      </Card>

      <Card className="grid gap-4">
        <h2 className="m-0 text-lg font-bold">{t("processLog")}</h2>
        <p className="text-sm text-muted">{t("processLogHint")}</p>
        {log.kind !== "ok" ? (
          <p className="text-sm text-muted" role="alert">
            {t("logUnavailable")}
          </p>
        ) : entries.length === 0 ? (
          <p className="text-sm text-muted">{t("noEntries")}</p>
        ) : (
          <ol className="grid gap-3">
            {entries.map((entry) => (
              <li key={entry.id} className="grid min-w-0 gap-1 border-s-2 border-line pe-2 ps-3">
                <span className="flex flex-wrap items-center gap-2 text-sm">
                  <Chip>{t.has(`kind_${entry.kind}`) ? t(`kind_${entry.kind}`) : t("kind_note")}</Chip>
                  <span className="text-muted">{when(entry.createdAt)}</span>
                </span>
                <p className="text-md">{entry.body.text}</p>
              </li>
            ))}
          </ol>
        )}
        <ProcessLogForm submissionId={value.id} />
      </Card>

      <Button size="sm" variant="secondary" asChild className="justify-self-start">
        <Link href={base}>{t("backToCatalogue")}</Link>
      </Button>
    </PageShell>
  );
}
