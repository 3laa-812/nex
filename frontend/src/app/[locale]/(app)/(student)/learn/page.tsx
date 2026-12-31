import { getLocale, getTranslations } from "next-intl/server";
import { StartRoadmapButton } from "@/features/roadmap";
import { fetchMyRoadmapsServer, fetchRoadmapCatalogServer } from "@/shared/api/learning.server";
import { fetchStudentProfileServer } from "@/shared/api/profile.server";
import { getMe } from "@/shared/auth/server";
import { Link } from "@/shared/i18n/navigation";
import { localized } from "@/shared/lib/localized";
import { Card, PageHeader, PageShell, RetryState } from "@/shared/ui";

export const instant = false;

/** Roadmap list: what the student started, then what is published for their
 *  track. Both halves can be empty on the deployed API, so both explain it. */
export default async function LearnPage() {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "learn" });
  const me = await getMe();
  if (!me) return null;

  const profile = await fetchStudentProfileServer();
  const trackId = profile?.profile.trackInterest[0];
  const [mineRead, catalogRead] = await Promise.all([fetchMyRoadmapsServer(), fetchRoadmapCatalogServer(trackId)]);
  if (mineRead.kind !== "ok" || catalogRead.kind !== "ok") {
    return (
      <PageShell narrow>
        <PageHeader title={t("title")} summary={t("subtitle")} />
        <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
      </PageShell>
    );
  }
  const mine = mineRead.value.items;
  const catalog = catalogRead.value.items;
  const startedIds = new Set(mine.map((item) => item.roadmapId));
  const titles = new Map(catalog.map((item) => [item.id, localized(item.title, locale)]));

  return (
    <PageShell narrow>
      <PageHeader title={t("title")} summary={t("subtitle")} />

      <Card>
        <h2 className="text-lg font-bold">{t("started")}</h2>
        {mine.length === 0 ? (
          <>
            <p className="mt-2 text-sm text-muted">{t("emptyStarted")}</p>
            <p className="nex-help mt-1">{t("emptyStartedHelp")}</p>
          </>
        ) : (
          <ul className="mt-3 space-y-3">
            {mine.map((item) => (
              <li key={item.id} className="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <Link href={`/learn/${item.roadmapId}`} className="font-bold underline">
                    {titles.get(item.roadmapId) ?? t("roadmapFallback")}
                  </Link>
                  <p className="text-xs text-muted">
                    {t(`status_${item.status}`)} · {t("version", { version: item.roadmapVersion })}
                  </p>
                </div>
                <Link href={`/learn/${item.roadmapId}`} className="text-sm text-accent-text underline">
                  {t("openRoadmap")}
                </Link>
              </li>
            ))}
          </ul>
        )}
      </Card>

      <Card>
        <h2 className="text-lg font-bold">{t("published")}</h2>
        {catalog.length === 0 ? (
          <>
            <p className="mt-2 text-sm text-muted">{t("emptyPublished")}</p>
            <p className="nex-help mt-1">{t("emptyPublishedHelp")}</p>
            <Link href="/settings/profile" className="mt-3 inline-block text-accent-text underline">
              {t("changeTrack")}
            </Link>
          </>
        ) : (
          <ul className="mt-3 space-y-4">
            {catalog.map((item) => (
              <li key={item.id} className="space-y-1">
                <p className="font-bold">{localized(item.title, locale)}</p>
                <p className="text-sm text-muted">{localized(item.summary, locale)}</p>
                <p className="text-xs text-muted">{t("version", { version: item.version })}</p>
                <div className="pt-1">
                  {startedIds.has(item.id) ? (
                    <Link href={`/learn/${item.id}`} className="text-sm text-accent-text underline">
                      {t("openRoadmap")}
                    </Link>
                  ) : (
                    <StartRoadmapButton roadmapId={item.id} />
                  )}
                </div>
              </li>
            ))}
          </ul>
        )}
      </Card>
    </PageShell>
  );
}
