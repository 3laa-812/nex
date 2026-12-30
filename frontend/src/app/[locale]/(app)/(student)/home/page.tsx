import { getLocale, getTranslations } from "next-intl/server";
import { nextTopic, progressOf, topicViews } from "@/entities/roadmap";
import {
  fetchDashboardServer,
  fetchMyRoadmapServer,
  fetchMyRoadmapsServer,
  fetchRoadmapServer,
  fetchStreakServer,
} from "@/shared/api/learning.server";
import { requireSession } from "@/shared/auth/guards";
import { Link } from "@/shared/i18n/navigation";
import { localized } from "@/shared/lib/localized";
import { formatDateTime } from "@/shared/lib/timezone";
import { Card, Heading, Progress } from "@/shared/ui";

export const instant = false;

/**
 * The student dashboard. One clear next step first, then progress that is
 * backed by the API, then sessions and shortcuts. Every section has an honest
 * empty state: the deployed API can answer with empty collections.
 */
export default async function HomePage() {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "home" });
  const learn = await getTranslations({ locale, namespace: "learn" });
  const me = await requireSession(locale);

  const [dashboard, streak, myRoadmaps] = await Promise.all([
    fetchDashboardServer(),
    fetchStreakServer(),
    fetchMyRoadmapsServer(),
  ]);

  const active = myRoadmaps.filter((r) => r.status === "active");
  const firstActive = active[0] ?? null;
  const [activeDetail, activeRoadmap] = firstActive
    ? await Promise.all([fetchMyRoadmapServer(firstActive.id), fetchRoadmapServer(firstActive.roadmapId)])
    : [null, null];

  const views = topicViews(activeRoadmap, activeDetail);
  const next = nextTopic(views);
  const progress = progressOf(views);
  const recommendations = dashboard?.recommendations?.items ?? [];
  const openItem = (dashboard?.openActionItems ?? []).find((item) => item.state === "open") ?? null;
  // The dashboard contract marks these required, but a partial deployment must
  // still render: every list is read defensively.
  const skills = dashboard?.skills?.items ?? [];
  const upcoming = dashboard?.upcomingMentoring ?? [];
  const streakNow = streak ?? dashboard?.activity ?? null;

  return (
    <main className="mx-auto w-full max-w-3xl flex-1 space-y-6 px-4 py-8">
      <Heading>{t("greeting", { name: me.displayName })}</Heading>

      <Card>
        <h2 className="text-lg font-bold">{t("nextStep")}</h2>
        {openItem ? (
          <>
            <p className="mt-2 text-md">{openItem.title}</p>
            <p className="nex-help mt-1">{t("nextStepActionItem")}</p>
          </>
        ) : next ? (
          <>
            <p className="mt-2 text-md">{localized(next.topic.title, locale)}</p>
            <Link
              href={`/learn/${firstActive?.roadmapId}/topics/${next.topic.id}`}
              className="mt-3 inline-block text-accent-text underline"
            >
              {t("continueStep")}
            </Link>
          </>
        ) : recommendations.length ? (
          <>
            <p className="mt-2 text-md">{recommendations[0].title}</p>
            <Link href="/learn" className="mt-3 inline-block text-accent-text underline">
              {t("openLearn")}
            </Link>
          </>
        ) : (
          <>
            <p className="mt-2 text-muted">{t("nextStepEmpty")}</p>
            <Link href="/learn" className="mt-3 inline-block text-accent-text underline">
              {t("openLearn")}
            </Link>
          </>
        )}
      </Card>

      <Card>
        <h2 className="text-lg font-bold">{t("roadmapProgress")}</h2>
        {firstActive && progress.total > 0 ? (
          <div className="mt-2 space-y-2">
            <p className="text-sm">
              {activeRoadmap ? localized(activeRoadmap.title, locale) : learn("roadmapFallback")}
            </p>
            <p className="text-sm text-muted">{learn("progressOf", { done: progress.done, total: progress.total })}</p>
            <Progress
              value={progress.percent}
              label={learn("progressOf", { done: progress.done, total: progress.total })}
            />
            <Link href={`/learn/${firstActive.roadmapId}`} className="text-sm text-accent-text underline">
              {learn("openRoadmap")}
            </Link>
          </div>
        ) : (
          <p className="mt-2 text-sm text-muted">{t("noRoadmaps")}</p>
        )}
      </Card>

      <Card>
        <h2 className="text-lg font-bold">{t("skills")}</h2>
        {skills.length === 0 ? (
          <>
            <p className="mt-2 text-sm text-muted">{t("noSkills")}</p>
            <p className="nex-help mt-1">{t("noSkillsHelp")}</p>
          </>
        ) : (
          <ul className="mt-2 space-y-1 text-sm">
            {skills.slice(0, 5).map((skill) => (
              <li key={skill.skillId}>
                {t("skillLevel", { level: skill.level })}
                {typeof skill.confidence === "number" ? ` · ${t("skillConfidence")}` : ""}
              </li>
            ))}
          </ul>
        )}
      </Card>

      <Card>
        <h2 className="text-lg font-bold">{t("streak")}</h2>
        {streakNow ? (
          <div className="mt-2 space-y-1 text-sm">
            <p>{t("streakValue", { days: streakNow.currentStreak })}</p>
            <p className="text-muted">{t("streakLongest", { days: streakNow.longestStreak })}</p>
          </div>
        ) : (
          <p className="mt-2 text-sm text-muted">{t("noStreak")}</p>
        )}
      </Card>

      <Card>
        <h2 className="text-lg font-bold">{t("upcomingBookings")}</h2>
        {upcoming.length === 0 ? (
          <p className="mt-2 text-sm text-muted">{t("noUpcoming")}</p>
        ) : (
          <ul className="mt-2 space-y-2 text-sm">
            {upcoming.map((booking) => (
              <li key={booking.id}>
                {booking.kind} · <span dir="ltr">{formatDateTime(booking.start, locale, me.timezone)}</span>
              </li>
            ))}
          </ul>
        )}
      </Card>

    </main>
  );
}
