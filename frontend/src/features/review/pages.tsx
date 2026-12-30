import { getLocale, getTranslations } from "next-intl/server";
import { Link } from "@/shared/i18n/navigation";
import { Button, Card, Chip, EmptyState, ErrorState, Heading } from "@/shared/ui";
import { localized } from "@/shared/lib/localized";
import { formatDayTime } from "@/shared/lib/timezone";
import { ReviewForm } from "./actions";
import { deliverableTypeKey } from "@/features/mission/model";
import { QUEUE_STATES, getAssignment, getQueue, type QueueState } from "./data.server";

const base = "/reviewer/queue";

function Frame({ children }: { children: React.ReactNode }) {
  return <main className="mx-auto grid w-full max-w-5xl gap-8 px-4 py-8 sm:px-8">{children}</main>;
}

function Retry({ href, t }: { href: string; t: (key: "readFailed" | "readFailedHint" | "retry") => string }) {
  return (
    <ErrorState
      title={t("readFailed")}
      text={t("readFailedHint")}
      action={
        <Button size="sm" variant="secondary" asChild>
          <a href={href}>{t("retry")}</a>
        </Button>
      }
    />
  );
}

export async function ReviewerQueue({ state }: { state: QueueState }) {
  const [locale, t, queue] = await Promise.all([
    getLocale(),
    getTranslations("review"),
    getQueue(state),
  ]);
  return (
    <Frame>
      <header className="grid max-w-3xl gap-3">
        <p className="font-bold text-accent-text">{t("eyebrow")}</p>
        <Heading>{t("queue")}</Heading>
        <p className="max-w-prose text-lg text-muted">{t("queueIntro")}</p>
      </header>
      <nav aria-label={t("stateFilter")} className="flex flex-wrap gap-2">
        {QUEUE_STATES.map((option) => (
          <Button key={option} size="sm" variant={option === state ? "primary" : "secondary"} asChild>
            <Link href={`${base}?state=${option}`}>{t(`state_${option}`)}</Link>
          </Button>
        ))}
      </nav>
      {queue.kind === "forbidden" ? (
        <EmptyState title={t("notReviewer")} text={t("notReviewerHint")} />
      ) : queue.kind !== "ok" ? (
        <Retry href={`/${locale}${base}?state=${state}`} t={t} />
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
                    {t("due", { when: formatDayTime(item.dueAt, locale, null) })}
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
    </Frame>
  );
}

export async function ReviewAssignment({ assignmentId }: { assignmentId: string }) {
  const [locale, t, mt, assignment] = await Promise.all([
    getLocale(),
    getTranslations("review"),
    getTranslations("mission"),
    getAssignment(assignmentId),
  ]);
  if (assignment.kind === "forbidden") {
    return (
      <Frame>
        <EmptyState title={t("notReviewer")} text={t("notReviewerHint")} />
      </Frame>
    );
  }
  if (assignment.kind === "missing") {
    return (
      <Frame>
        <EmptyState title={t("missingAssignment")} text={t("missingAssignmentHint")} />
      </Frame>
    );
  }
  if (assignment.kind !== "ok") {
    return (
      <Frame>
        <Retry href={`/${locale}/reviewer/assignments/${assignmentId}`} t={t} />
      </Frame>
    );
  }
  const value = assignment.value;
  const { snapshot, rubric } = value;
  const artifactLabel = (key: string) => {
    const messageKey = deliverableTypeKey(key);
    return messageKey ? mt(messageKey) : key;
  };
  return (
    <Frame>
      <header className="grid max-w-3xl gap-3">
        <p className="font-bold text-accent-text">{t("eyebrow")}</p>
        <Heading>{value.missionTitle}</Heading>
        <p className="flex flex-wrap items-center gap-2 text-sm">
          <Chip tone="surface">{t(`state_${value.state}`)}</Chip>
          <span className="text-muted">{t("attemptLine", { attempt: value.attempt })}</span>
          <span className="text-muted">{t(`kind_${value.reviewerKind}`)}</span>
        </p>
      </header>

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
            {t("submitted", { when: formatDayTime(snapshot.submittedAt, locale, null) })}
          </p>
        )}
        {snapshot.artifacts.length === 0 ? (
          <p className="text-sm text-muted">{t("noArtifacts")}</p>
        ) : (
          <ul className="grid gap-1 text-sm">
            {snapshot.artifacts.map((artifact) => (
              <li key={`${artifact.deliverableKey}-${artifact.uploadId}`}>
                <bdi>{artifactLabel(artifact.deliverableKey)}</bdi>
                <span className="text-muted"> · {t("uploadRef", { id: artifact.uploadId.slice(0, 8) })}</span>
              </li>
            ))}
          </ul>
        )}
        {snapshot.snapshotUrl && (
          <p className="text-sm">
            <span className="text-muted">{t("snapshot")}: </span>
            <bdi>{snapshot.snapshotUrl}</bdi>
          </p>
        )}
        <p className="text-sm text-muted">{t("previewMissing")}</p>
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
                  <Chip tone="surface">{t(`logKind_${entry.kind}`)}</Chip>
                  <span className="text-muted">
                    {formatDayTime(entry.createdAt, locale, null)}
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
              label: localized(criterion.label, locale),
              levels: criterion.levels.map((level) => ({
                score: level.score,
                label: `${level.score} · ${localized(level.description, locale)}`,
              })),
            }))}
          />
        )}
      </Card>

      <Button size="sm" variant="secondary" asChild>
        <Link href={base}>{t("backToQueue")}</Link>
      </Button>
    </Frame>
  );
}
