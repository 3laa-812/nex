import { getLocale, getTranslations } from "next-intl/server";
import { nextTopic, progressOf, topicViews } from "@/entities/roadmap";
import { getSkills } from "@/shared/api/catalogue.server";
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
import { Button, Card, Heading, PageShell, Progress, RetryState } from "@/shared/ui";

export const instant = false;

/**
 * The student dashboard: one clear next step, then progress backed by the API.
 * A failed read is reported as a failure, never drawn as an empty state.
 */
export default async function HomePage() {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "home" });
  const learn = await getTranslations({ locale, namespace: "learn" });
  const me = await requireSession(locale);

  const [dashboardRead, streakRead, roadmapsRead] = await Promise.all([
    fetchDashboardServer(),
    fetchStreakServer(),
    fetchMyRoadmapsServer(),
  ]);
  const dashboard = dashboardRead.kind === "ok" ? dashboardRead.value : null;
  const failed = dashboardRead.kind === "error" || streakRead.kind === "error" || roadmapsRead.kind === "error";

  const myRoadmaps = roadmapsRead.kind === "ok" ? roadmapsRead.value.items : [];
  const firstActive = myRoadmaps.find((r) => r.status === "active") ?? null;
  const [detailRead, roadmapRead] = firstActive
    ? await Promise.all([fetchMyRoadmapServer(firstActive.id), fetchRoadmapServer(firstActive.roadmapId)])
    : [null, null];
  const activeDetail = detailRead?.kind === "ok" ? detailRead.value : null;
  const activeRoadmap = roadmapRead?.kind === "ok" ? roadmapRead.value : null;

  const views = topicViews(activeRoadmap, activeDetail);
  const next = nextTopic(views);
  const progress = progressOf(views);
  const recommendation = dashboard?.recommendations?.items?.[0] ?? null;
  const openItem = (dashboard?.openActionItems ?? []).find((item) => item.state === "open") ?? null;
  // The dashboard contract marks these required, but a partial deployment must
  // still render: every list is read defensively.
  const skills = (dashboard?.skills?.items ?? []).slice(0, 5);
  const upcoming = dashboard?.upcomingMentoring ?? [];
  const streak = streakRead.kind === "ok" ? streakRead.value : (dashboard?.activity ?? null);
  const names = await getSkills(skills.map((skill) => skill.skillId));

  // One next step, one primary button.
  const step = openItem
    ? { title: openItem.title, help: t("nextStepActionItem"), href: "/learn", action: t("openLearn") }
    : next && firstActive
      ? {
          title: localized(next.topic.title, locale),
          help: null,
          href: `/learn/${firstActive.roadmapId}/topics/${next.topic.id}`,
          action: t("continueStep"),
        }
      : {
          title: recommendation?.title ?? t("nextStepEmpty"),
          help: null,
          href: "/learn",
          action: t("openLearn"),
        };

  return (
    <PageShell narrow>
      <Heading>{t("greeting", { name: me.displayName })}</Heading>
      {failed && <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />}

      {!failed && (
        <Card tone="sun" className="grid justify-items-start gap-3">
          <h2 className="m-0 text-lg font-bold">{t("nextStep")}</h2>
          <p className="m-0 text-md">{step.title}</p>
          {step.help && <p className="m-0 text-sm">{step.help}</p>}
          <Button size="sm" asChild>
            <Link href={step.href}>{step.action}</Link>
          </Button>
        </Card>
      )}

      {firstActive && progress.total > 0 && (
        <Card className="grid gap-2">
          <h2 className="m-0 text-lg font-bold">{t("roadmapProgress")}</h2>
          <p className="text-sm">
            {activeRoadmap ? localized(activeRoadmap.title, locale) : learn("roadmapFallback")}
          </p>
          <p className="text-sm text-muted">{learn("progressOf", { done: progress.done, total: progress.total })}</p>
          <Progress value={progress.percent} label={learn("progressOf", { done: progress.done, total: progress.total })} />
          <Button size="sm" variant="text" asChild className="justify-self-start">
            <Link href={`/learn/${firstActive.roadmapId}`}>{learn("openRoadmap")}</Link>
          </Button>
        </Card>
      )}
      {roadmapsRead.kind === "ok" && !firstActive && (
        <Card>
          <h2 className="m-0 text-lg font-bold">{t("roadmapProgress")}</h2>
          <p className="mt-2 text-sm text-muted">{t("noRoadmaps")}</p>
        </Card>
      )}

      {dashboard && (
        <Card className="grid gap-3">
          <h2 className="m-0 text-lg font-bold">{t("skills")}</h2>
          {skills.length === 0 ? (
            <>
              <p className="text-sm text-muted">{t("noSkills")}</p>
              <p className="nex-help">{t("noSkillsHelp")}</p>
            </>
          ) : (
            <ul className="grid gap-2 text-sm">
              {skills.map((skill) => (
                <li key={skill.skillId} className="flex flex-wrap justify-between gap-2">
                  <bdi className="font-bold">
                    {localized(names.matches.get(skill.skillId)?.name, locale) || t("unknownSkill")}
                  </bdi>
                  <span className="text-muted">{t("skillLevel", { level: skill.level })}</span>
                </li>
              ))}
            </ul>
          )}
        </Card>
      )}

      {streak && (
        <Card className="grid gap-1 text-sm">
          <h2 className="m-0 text-lg font-bold">{t("streak")}</h2>
          <p>{t("streakValue", { days: streak.currentStreak })}</p>
          <p className="text-muted">{t("streakLongest", { days: streak.longestStreak })}</p>
        </Card>
      )}

      {dashboard && (
        <Card className="grid gap-2">
          <h2 className="m-0 text-lg font-bold">{t("upcomingBookings")}</h2>
          {upcoming.length === 0 ? (
            <p className="text-sm text-muted">{t("noUpcoming")}</p>
          ) : (
            <ul className="grid gap-2 text-sm">
              {upcoming.map((booking) => (
                <li key={booking.id}>
                  {t(booking.kind === "mock_interview" ? "bookingMockInterview" : "bookingSession")} ·{" "}
                  <span dir="ltr">{formatDateTime(booking.start, locale, me.timezone)}</span>{" "}
                  <Link href={`/sessions/${booking.id}`} className="underline">
                    {t("openBooking")}
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </Card>
      )}
    </PageShell>
  );
}
