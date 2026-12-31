import { getLocale, getTranslations } from "next-intl/server";
import { Link } from "@/shared/i18n/navigation";
import { requireSession } from "@/shared/auth/guards";
import {
  Button,
  Card,
  Chip,
  EmptyState,
  FilterChips,
  PageHeader,
  PageShell,
  RetryState,
} from "@/shared/ui";
import { localized } from "@/shared/lib/localized";
import { formatDayTime } from "@/shared/lib/timezone";
import { ReviewForm } from "./actions";
import { deliverableTypeKey } from "@/features/mission/model";
import { QUEUE_STATES, getAssignment, getQueue, type QueueState } from "./data.server";

const base = "/reviewer/queue";

export async function ReviewerQueue({ state }: { state: QueueState }) {
  const locale = await getLocale();
  const [me, t, queue] = await Promise.all([
    requireSession(locale),
    getTranslations("review"),
    getQueue(state),
  ]);
  return (
    <PageShell narrow>
      <PageHeader eyebrow={t("eyebrow")} title={t("queue")} summary={t("queueIntro")} />
      <FilterChips
        label={t("stateFilter")}
        items={QUEUE_STATES.map((option) => ({
          href: `${base}?state=${option}`,
          label: t(`state_${option}`),
          current: option === state,
        }))}
      />
      {queue.kind === "forbidden" ? (
        <EmptyState title={t("notReviewer")} text={t("notReviewerHint")} />
      ) : queue.kind !== "ok" ? (
        <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
      ) : queue.value.items.length === 0 ? (
        <EmptyState
          title={state === "assigned" ? t("noAssignments") : t("noInState")}
          text={state === "assigned" ? t("noAssignmentsHint") : t("noInStateHint")}
        />
      ) : (
        <ul className="grid gap-4">
          {queue.value.items.map((item) => (
            <li key={item.id}>
              <Card className="grid gap-2">
                <span className="flex flex-wrap items-center gap-2 text-sm">
                  <Chip tone="surface">{t(`state_${item.state}`)}</Chip>
                  <span className="text-muted">{t(`kind_${item.reviewerKind}`)}</span>
                  <span className="text-muted">
                    {t("due", { when: formatDayTime(item.dueAt, locale, me.timezone) })}
                  </span>
                </span>
                <h2 className="text-xl font-black">
                  <bdi>{item.missionTitle}</bdi>
                </h2>
                <p className="text-sm text-muted">
                  {t("attemptLine", { attempt: item.attempt })} · {t(`submission_${item.submissionState}`)}
                </p>
                <Button size="sm" variant="secondary" asChild>
                  <Link href={`/reviewer/assignments/${item.id}`} className="w-fit">
                    {t("openAssignment")}
                  </Link>
                </Button>
              </Card>
            </li>
          ))}
        </ul>
      )}
      {queue.kind === "ok" && queue.value.nextCursor && <p className="text-sm text-muted">{t("morePages")}</p>}
    </PageShell>
  );
}

export async function ReviewAssignment({ assignmentId }: { assignmentId: string }) {
  const locale = await getLocale();
  const [me, t, mt, assignment] = await Promise.all([
    requireSession(locale),
    getTranslations("review"),
    getTranslations("mission"),
    getAssignment(assignmentId),
  ]);
  if (assignment.kind === "forbidden") {
    return (
      <PageShell narrow>
        <EmptyState title={t("notReviewer")} text={t("notReviewerHint")} />
      </PageShell>
    );
  }
  if (assignment.kind === "missing") {
    return (
      <PageShell narrow>
        <EmptyState title={t("missingAssignment")} text={t("missingAssignmentHint")} />
      </PageShell>
    );
  }
  if (assignment.kind !== "ok") {
    return (
      <PageShell narrow>
        <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
      </PageShell>
    );
  }
  const value = assignment.value;
  const { snapshot, rubric } = value;
  const artifactLabel = (key: string) => {
    const messageKey = deliverableTypeKey(key);
    return messageKey ? mt(messageKey) : key;
  };
  return (
    <PageShell narrow>
      <PageHeader eyebrow={t("eyebrow")} title={value.missionTitle}>
        <p className="m-0 flex flex-wrap items-center gap-2 text-sm">
          <Chip tone="surface">{t(`state_${value.state}`)}</Chip>
          <span className="text-muted">{t("attemptLine", { attempt: value.attempt })}</span>
          <span className="text-muted">{t(`kind_${value.reviewerKind}`)}</span>
        </p>
      </PageHeader>

      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("submission")}</h2>
        {snapshot.summary && <p className="text-sm">{snapshot.summary}</p>}
        {snapshot.repoUrl && (
          <p className="text-sm">
            <span className="text-muted">{t("repo")}: </span>
            <bdi>{snapshot.repoUrl}</bdi>
          </p>
        )}
        {snapshot.commitSha && (
          <p className="text-sm">
            <span className="text-muted">{t("commit")}: </span>
            <bdi>{snapshot.commitSha}</bdi>
          </p>
        )}
        {snapshot.submittedAt && (
          <p className="text-sm text-muted">
            {t("submitted", { when: formatDayTime(snapshot.submittedAt, locale, me.timezone) })}
          </p>
        )}
        {snapshot.artifacts.length === 0 ? (
          <p className="text-sm text-muted">{t("noArtifacts")}</p>
        ) : (
          <ul className="grid gap-1 text-sm">
            {snapshot.artifacts.map((artifact, index) => (
              <li key={`${artifact.deliverableKey}-${artifact.uploadId}`}>
                <bdi>{artifactLabel(artifact.deliverableKey)}</bdi>
                <span className="text-muted"> · {mt("fileNumber", { number: index + 1 })}</span>
              </li>
            ))}
          </ul>
        )}
        {snapshot.snapshotUrl && (
          <Button size="sm" variant="secondary" asChild className="justify-self-start">
            <a href={snapshot.snapshotUrl} target="_blank" rel="noreferrer noopener">
              {t("openSnapshot")}
            </a>
          </Button>
        )}
      </Card>

      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("processLog")}</h2>
        {value.processLog.length === 0 ? (
          <p className="text-sm text-muted">{t("noEntries")}</p>
        ) : (
          <ol className="grid gap-3">
            {value.processLog.map((entry) => (
              <li key={entry.id} className="grid min-w-0 gap-1 border-s-2 border-line pe-2 ps-3">
                <span className="flex flex-wrap items-center gap-2 text-sm">
                  <Chip>{t.has(`logKind_${entry.kind}`) ? t(`logKind_${entry.kind}`) : t("logKind_note")}</Chip>
                  <span className="text-muted">
                    {formatDayTime(entry.createdAt, locale, me.timezone)}
                  </span>
                </span>
                <p className="text-md">{entry.body.text}</p>
              </li>
            ))}
          </ol>
        )}
      </Card>

      <Card className="grid gap-4">
        <h2 className="text-lg font-bold">{localized(rubric.title, locale)}</h2>
        <p className="text-sm text-muted">{t("rubricVersion", { version: rubric.version })}</p>
        {value.submissionState === "verified" || value.state === "completed" ? (
          <p className="text-sm text-muted">{t("alreadyReviewed")}</p>
        ) : (
          <ReviewForm
            submissionId={value.submissionId}
            rubricId={rubric.id}
            criteria={rubric.criteria.map((criterion) => ({
              key: criterion.key,
              weight: criterion.weight,
              label: localized(criterion.label, locale),
              levels: criterion.levels.map((level) => ({
                score: level.score,
                label: localized(level.description, locale),
              })),
            }))}
          />
        )}
      </Card>

      <Button size="sm" variant="secondary" asChild className="justify-self-start">
        <Link href={base}>{t("backToQueue")}</Link>
      </Button>
    </PageShell>
  );
}
