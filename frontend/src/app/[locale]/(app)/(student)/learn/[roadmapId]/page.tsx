import { getLocale, getTranslations } from "next-intl/server";
import { notFound } from "next/navigation";
import { progressOf, stageViews, topicViews } from "@/entities/roadmap";
import { StartRoadmapButton, TopicStatusBadge } from "@/features/roadmap";
import { fetchMyRoadmapServer, fetchRoadmapServer } from "@/shared/api/learning.server";
import { getMe } from "@/shared/auth/server";
import { Link } from "@/shared/i18n/navigation";
import { localized } from "@/shared/lib/localized";
import { Card, Heading, PageShell, Progress, RetryState, Staircase } from "@/shared/ui";

export const instant = false;

/** One roadmap: the published stages and the student's own topic states. */
export default async function RoadmapPage({ params }: PageProps<"/[locale]/learn/[roadmapId]">) {
  const { locale: routeLocale, roadmapId } = await params;
  const locale = routeLocale ?? (await getLocale());
  const t = await getTranslations({ locale, namespace: "learn" });
  const me = await getMe();
  if (!me) return null;

  const [roadmapRead, detailRead] = await Promise.all([
    fetchRoadmapServer(roadmapId),
    fetchMyRoadmapServer(roadmapId),
  ]);
  if (roadmapRead.kind === "missing") notFound();
  // "Not started" is a 404 on the second read; any other failure must not offer "Start".
  if (roadmapRead.kind !== "ok" || (detailRead.kind !== "ok" && detailRead.kind !== "missing")) {
    return (
      <PageShell narrow>
        <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
      </PageShell>
    );
  }
  const roadmap = roadmapRead.value;
  const detail = detailRead.kind === "ok" ? detailRead.value : null;

  const views = topicViews(roadmap, detail);
  const groups = stageViews(views);
  const progress = progressOf(views);

  return (
    <PageShell narrow>
      <div className="space-y-1">
        <Heading>{localized(roadmap.title, locale)}</Heading>
        <p className="text-muted">{localized(roadmap.summary, locale)}</p>
        <p className="text-xs text-muted">
          {t("version", { version: roadmap.version })} · {t("topicsCount", { count: views.length })}
        </p>
      </div>

      <Card>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h2 className="text-lg font-bold">{t("progressTitle")}</h2>
          {detail ? (
            <TopicStatusBadge
              status={detail.status === "completed" ? "done" : detail.status === "paused" ? "todo" : "doing"}
              label={t(`status_${detail.status}`)}
            />
          ) : (
            <StartRoadmapButton roadmapId={roadmapId} />
          )}
        </div>
        {views.length === 0 ? (
          <p className="mt-2 text-sm text-muted">{t("noTopics")}</p>
        ) : (
          <div className="mt-3 space-y-2">
            <p className="text-sm text-muted">{t("progressOf", { done: progress.done, total: progress.total })}</p>
            {views.length <= 12 ? (
              <Staircase
                total={views.length}
                done={progress.done}
                active={Boolean(detail)}
                label={t("progressOf", { done: progress.done, total: progress.total })}
              />
            ) : (
              <Progress value={progress.percent} label={t("progressOf", { done: progress.done, total: progress.total })} />
            )}
            {!detail && <p className="nex-help">{t("notStartedHelp")}</p>}
          </div>
        )}
      </Card>

      {groups.map((group) => (
        <Card key={group.stage.id}>
          <h2 className="text-lg font-bold">{localized(group.stage.title, locale)}</h2>
          <ol className="mt-3 space-y-3">
            {group.topics.map((view) => {
              const status = view.progress?.status ?? "todo";
              return (
                <li key={view.topic.id} className="flex flex-wrap items-start justify-between gap-2">
                  <div className="min-w-0">
                    <Link
                      href={`/learn/${roadmapId}/topics/${view.topic.id}`}
                      className="font-bold underline"
                    >
                      {localized(view.topic.title, locale)}
                    </Link>
                    <p className="text-sm text-muted">{localized(view.topic.outcome, locale)}</p>
                    {view.topic.estMinutes ? (
                      <p className="text-xs text-muted">{t("minutes", { count: view.topic.estMinutes })}</p>
                    ) : null}
                  </div>
                  <TopicStatusBadge status={status} label={t(`status_${status}`)} />
                </li>
              );
            })}
          </ol>
        </Card>
      ))}

      <Link href="/learn" className="inline-block text-sm text-accent-text underline">
        {t("backToLearn")}
      </Link>
    </PageShell>
  );
}
