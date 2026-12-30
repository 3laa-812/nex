import { getLocale, getTranslations } from "next-intl/server";
import { Link } from "@/shared/i18n/navigation";
import { formatDayTime } from "@/shared/lib/timezone";
import { Button, Card, Chip, EmptyState, ErrorState, Heading } from "@/shared/ui";
import { ProcessLogForm, ResubmitButton } from "./actions";
import { getMission, getProcessLog, getSubmission } from "./data.server";
import { deliverableTypeKey, submissionStateKey, typeKeyOf } from "./model";

const base = "/missions";

export async function SubmissionPage({ submissionId }: { submissionId: string }) {
  const [locale, t, submission] = await Promise.all([
    getLocale(),
    getTranslations("mission"),
    getSubmission(submissionId),
  ]);
  if (submission.kind === "missing") {
    return (
      <main className="mx-auto grid w-full max-w-5xl gap-6 px-4 py-8 sm:px-8">
        <EmptyState title={t("missingSubmission")} text={t("missingSubmissionHint")} />
      </main>
    );
  }
  if (submission.kind !== "ok") {
    return (
      <main className="mx-auto grid w-full max-w-5xl gap-6 px-4 py-8 sm:px-8">
        <ErrorState
          title={t("readFailed")}
          text={t("readFailedHint")}
          action={
            <Button size="sm" variant="secondary" asChild>
              <a href={`/${locale}/submissions/${submissionId}`}>{t("retry")}</a>
            </Button>
          }
        />
      </main>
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
  return (
    <main className="mx-auto grid w-full max-w-5xl gap-8 px-4 py-8 sm:px-8">
      <header className="grid max-w-3xl gap-3">
        <p className="font-bold text-accent-text">{t("submissionEyebrow")}</p>
        <Heading>{mission.kind === "ok" ? mission.value.title : t("submissionTitle")}</Heading>
        <p className="flex flex-wrap items-center gap-2 text-sm">
          <Chip tone="surface">{t(submissionStateKey(value.state))}</Chip>
          <span className="text-muted">{t("attemptValue", { attempt: value.attempt })}</span>
          {value.submittedAt && (
            <span className="text-muted">
              {t("submittedValue", { when: formatDayTime(value.submittedAt, locale, null) })}
            </span>
          )}
        </p>
      </header>

      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("submissionDetails")}</h2>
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
        <h3 className="text-sm font-bold">{t("artifacts")}</h3>
        {artifacts.length === 0 ? (
          <p className="text-sm text-muted">{t("noArtifacts")}</p>
        ) : (
          <ul className="grid gap-1 text-sm">
            {artifacts.map((artifact) => (
              <li key={`${artifact.deliverableKey}-${artifact.uploadId}`}>
                <bdi>{artifactLabel(artifact.deliverableKey)}</bdi>
                <span className="text-muted"> · {t("uploadRef", { id: artifact.uploadId.slice(0, 8) })}</span>
              </li>
            ))}
          </ul>
        )}
        <p className="text-sm text-muted">{t("artifactsMissing")}</p>
      </Card>

      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("reviews")}</h2>
        <p className="text-sm text-muted">{t("reviewsMissing")}</p>
      </Card>

      <Card className="grid gap-4">
        <h2 className="text-lg font-bold">{t("processLog")}</h2>
        <p className="text-sm text-muted">{t("processLogHint")}</p>
        {entries.length === 0 ? (
          <p className="text-sm text-muted">{t("noEntries")}</p>
        ) : (
          <ol className="grid gap-3">
            {entries.map((entry) => (
              <li key={entry.id} className="grid min-w-0 gap-1 border-s-2 border-line pe-2 ps-3">
                <span className="flex flex-wrap items-center gap-2 text-sm">
                  <Chip tone="surface">{t(`kind_${entry.kind}`)}</Chip>
                  <span className="text-muted">
                    {formatDayTime(entry.createdAt, locale, null)}
                  </span>
                </span>
                <p className="text-md">{entry.body.text}</p>
              </li>
            ))}
          </ol>
        )}
        {log.kind !== "ok" && <p className="text-sm text-muted">{t("logUnavailable")}</p>}
        <ProcessLogForm submissionId={value.id} />
      </Card>

      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("nextStep")}</h2>
        {value.state === "needs_revision" ? (
          <ResubmitButton submissionId={value.id} />
        ) : (
          <p className="text-sm text-muted">{t("resubmitUnavailable")}</p>
        )}
        <p className="text-sm text-muted">{t("timelineMissing")}</p>
      </Card>

      <Button size="sm" variant="secondary" asChild>
        <Link href={base}>{t("backToCatalogue")}</Link>
      </Button>
    </main>
  );
}
