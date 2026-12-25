import { getLocale, getTranslations } from "next-intl/server";
import type { components } from "@/shared/api/schema";
import { getWithSession } from "@/shared/auth/server";
import { Card } from "@/shared/ui";

export const instant = false;

type ApplicationPage = components["schemas"]["MentorApplicationPage"];
type Analytics = components["schemas"]["AdminAnalytics"];

export default async function AdminPage() {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "admin" });
  const [apps, analytics] = await Promise.all([
    getWithSession<ApplicationPage>("/v1/admin/mentor-applications"),
    getWithSession<Analytics>("/v1/admin/analytics"),
  ]);
  const items = apps?.items ?? [];
  const metrics = analytics
    ? [
        ["activeStudents", analytics.activeStudents],
        ["activeMentors", analytics.activeMentors],
        ["pendingApplications", analytics.pendingMentorApplications],
        ["missionEnrollments", analytics.missionEnrollments],
        ["missionCompletions", analytics.missionCompletions],
        ["submissionsTotal", analytics.submissionsTotal],
        ["submissionsVerified", analytics.submissionsVerified],
        ["bookingsTotal", analytics.bookingsTotal],
        ["bookingsCompleted", analytics.bookingsCompleted],
        ["bookingsCancelled", analytics.bookingsCancelled],
        ["verificationPending", analytics.verificationPending],
        ["reviewsCompleted", analytics.reviewsCompleted],
        ["openRooms", analytics.openRooms],
        ["messagesLast24h", analytics.messagesLast24h],
        ["openReports", analytics.openReports],
      ] as const
    : [];
  return (
    <main className="mx-auto w-full max-w-3xl flex-1 space-y-6 px-4 py-8">
      <h1 className="text-2xl font-bold">{t("title")}</h1>
      <Card>
        <h2 className="mb-3 text-lg font-semibold">{t("analytics")}</h2>
        {analytics ? (
          <>
            <dl className="grid grid-cols-2 gap-3 sm:grid-cols-3">
              {metrics.map(([key, value]) => (
                <div key={key}>
                  <dt className="text-xs text-muted">{t(key)}</dt>
                  <dd className="text-lg font-semibold">{value}</dd>
                </div>
              ))}
              <div>
                <dt className="text-xs text-muted">{t("avgReviewHours")}</dt>
                <dd className="text-lg font-semibold">
                  {analytics.avgReviewHours.toFixed(1)}
                </dd>
              </div>
            </dl>
          </>
        ) : (
          <p className="text-sm text-muted">{t("noAnalytics")}</p>
        )}
      </Card>
      <Card>
        <h2 className="text-lg font-semibold">{t("applications")}</h2>
        {items.length === 0 ? (
          <p className="text-sm text-muted">{t("noApplications")}</p>
        ) : (
          <ul className="space-y-2">
            {items.map((a) => (
              <li key={a.id}>
                {a.headline} · {a.kind} · {a.state}
              </li>
            ))}
          </ul>
        )}
      </Card>
    </main>
  );
}
