import { getLocale, getTranslations } from "next-intl/server";
import { notFound } from "next/navigation";
import { topicViews } from "@/entities/roadmap";
import { TopicActions, TopicStatusBadge } from "@/features/roadmap";
import { fetchMyRoadmapServer, fetchRoadmapServer } from "@/shared/api/learning.server";
import { getMe } from "@/shared/auth/server";
import { Link } from "@/shared/i18n/navigation";
import { localized } from "@/shared/lib/localized";
import { Card, Heading, Icon, PageShell, RetryState } from "@/shared/ui";

export const instant = false;

/** One topic: what to learn, what to do, the resources, and the student's state. */
export default async function TopicPage({
  params,
}: PageProps<"/[locale]/learn/[roadmapId]/topics/[topicId]">) {
  const { locale: routeLocale, roadmapId, topicId } = await params;
  const locale = routeLocale ?? (await getLocale());
  const t = await getTranslations({ locale, namespace: "learn" });
  const me = await getMe();
  if (!me) return null;

  const [roadmapRead, detailRead] = await Promise.all([
    fetchRoadmapServer(roadmapId),
    fetchMyRoadmapServer(roadmapId),
  ]);
  if (roadmapRead.kind === "missing") notFound();
  if (roadmapRead.kind !== "ok" || (detailRead.kind !== "ok" && detailRead.kind !== "missing")) {
    return (
      <PageShell narrow>
        <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
      </PageShell>
    );
  }
  const roadmap = roadmapRead.value;
  const detail = detailRead.kind === "ok" ? detailRead.value : null;

  const view = topicViews(roadmap, detail).find((item) => item.topic.id === topicId);
  if (!view) notFound();

  const status = view.progress?.status ?? "todo";
  // A started roadmap has no record for a topic until its first change: that is version 0.
  const version = detail ? (view.progress?.version ?? 0) : null;

  return (
    <PageShell narrow>
      <div className="space-y-1">
        <p className="text-xs text-muted">{localized(roadmap.title, locale)}</p>
        <Heading>{localized(view.topic.title, locale)}</Heading>
        <div className="pt-1">
          <TopicStatusBadge status={status} label={t(`status_${status}`)} />
        </div>
      </div>

      <Card>
        <h2 className="text-lg font-bold">{t("whatYouLearn")}</h2>
        <p className="mt-2 text-sm">{localized(view.topic.description, locale)}</p>
        <h3 className="mt-4 text-sm font-bold">{t("outcome")}</h3>
        <p className="mt-1 text-sm text-muted">{localized(view.topic.outcome, locale)}</p>
        {view.topic.estMinutes ? (
          <p className="mt-2 text-xs text-muted">{t("minutes", { count: view.topic.estMinutes })}</p>
        ) : null}
      </Card>

      <Card>
        <h2 className="text-lg font-bold">{t("resources")}</h2>
        {view.topic.resources.length === 0 ? (
          <p className="mt-2 text-sm text-muted">{t("noResources")}</p>
        ) : (
          <ul className="mt-2 space-y-2">
            {view.topic.resources.map((resource) => (
              <li key={resource.url}>
                <a
                  href={resource.url}
                  target="_blank"
                  rel="noreferrer noopener"
                  className="inline-flex items-center gap-2 text-sm text-accent-text underline"
                >
                  {localized(resource.title, locale)}
                  <Icon name="external" />
                </a>
              </li>
            ))}
          </ul>
        )}
      </Card>

      <Card>
        <h2 className="text-lg font-bold">{t("yourProgress")}</h2>
        <div className="mt-3">
          <TopicActions
            roadmapId={roadmapId}
            topicId={topicId}
            status={status}
            version={version}
          />
        </div>
      </Card>

      <Link href={`/learn/${roadmapId}`} className="inline-block text-sm text-accent-text underline">
        {t("backToRoadmap")}
      </Link>
    </PageShell>
  );
}
