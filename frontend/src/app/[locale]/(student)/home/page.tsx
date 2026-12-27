import { getLocale, getTranslations } from "next-intl/server";
import type { components } from "@/shared/api/schema";
import { getMe, getWithSession } from "@/shared/auth/server";
import { LogoutButton } from "@/features/auth/logout-button";
import { Link } from "@/shared/i18n/navigation";
import { formatDateTime } from "@/shared/lib/timezone";
import { Card, Heading } from "@/shared/ui";

export const instant = false;

type Dashboard = components["schemas"]["Dashboard"];

export default async function HomePage() {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "home" });
  const me = await getMe();
  const dashboard = await getWithSession<Dashboard>("/v1/me/dashboard");
  if (!me) return null;

  const upcoming = dashboard?.upcomingMentoring ?? [];
  const actions = dashboard?.openActionItems ?? [];
  const recommendations = dashboard?.recommendations?.items ?? [];

  return (
    <main className="mx-auto w-full max-w-3xl flex-1 space-y-6 px-4 py-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <Heading>{t("greeting", { name: me.displayName })}</Heading>
          <p className="text-sm text-muted">{me.email}</p>
        </div>
        <div className="flex flex-wrap gap-2">
          {me.roles.includes("mentor") && (
            <Link href="/mentor" className="nex-btn" data-variant="secondary" data-size="sm">
              {t("mentorArea")}
            </Link>
          )}
          {me.roles.includes("admin") && (
            <Link href="/admin" className="nex-btn" data-variant="secondary" data-size="sm">
              {t("adminArea")}
            </Link>
          )}
          <Link href="/settings" className="nex-btn" data-variant="secondary" data-size="sm">
            {t("settings")}
          </Link>
          <LogoutButton />
        </div>
      </div>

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
