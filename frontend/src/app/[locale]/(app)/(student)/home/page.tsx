import { getLocale, getTranslations } from "next-intl/server";
import type { components } from "@/shared/api/schema";
import { requireSession } from "@/shared/auth/guards";
import { getWithSession } from "@/shared/auth/server";
import { formatDateTime } from "@/shared/lib/timezone";
import { Card, Heading } from "@/shared/ui";

export const instant = false;

type Dashboard = components["schemas"]["Dashboard"];

export default async function HomePage() {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "home" });
  const me = await requireSession(locale);
  const dashboard = await getWithSession<Dashboard>("/v1/me/dashboard");

  const upcoming = dashboard?.upcomingMentoring ?? [];
  const actions = dashboard?.openActionItems ?? [];
  const recommendations = dashboard?.recommendations?.items ?? [];

  return (
    <main className="mx-auto w-full max-w-3xl flex-1 space-y-6 px-4 py-8">
      <Heading>{t("greeting", { name: me.displayName })}</Heading>

      <Card>
        <h2 className="text-lg font-bold">{t("streak")}</h2>
        <p>{t("streakValue", { days: dashboard?.activity.currentStreak ?? 0 })}</p>
      </Card>

      <Card>
        <h2 className="text-lg font-bold">{t("upcomingBookings")}</h2>
        {upcoming.length === 0 ? (
          <p className="text-sm text-muted">{t("noUpcoming")}</p>
        ) : (
          <ul className="space-y-2">
            {upcoming.map((b) => (
              <li key={b.id}>
                {b.kind} · {formatDateTime(b.start, locale, me.timezone)}
              </li>
            ))}
          </ul>
        )}
      </Card>

      <Card>
        <h2 className="text-lg font-bold">{t("actionItems")}</h2>
        {actions.length === 0 ? (
          <p className="text-sm text-muted">{t("noActions")}</p>
        ) : (
          <ul className="list-disc space-y-1 ps-5">
            {actions.map((a) => (
              <li key={a.id}>{a.title}</li>
            ))}
          </ul>
        )}
      </Card>

      <Card>
        <h2 className="text-lg font-bold">{t("nextSteps")}</h2>
        {recommendations.length === 0 ? (
          <p className="text-sm text-muted">{t("noNextSteps")}</p>
        ) : (
          <ul className="space-y-2">
            {recommendations.map((r) => (
              <li key={r.roadmapId}>
                {r.title} · {r.reasons.join(", ")}
              </li>
            ))}
          </ul>
        )}
      </Card>
    </main>
  );
}
