import { getLocale, getTranslations } from "next-intl/server";
import type { components } from "@/shared/api/schema";
import { getWithSession } from "@/shared/auth/server";
import { Card } from "@/shared/ui";

export const instant = false;

type BookingList = components["schemas"]["BookingListResponse"];

export default async function MentorPage() {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "mentor" });
  const bookings = await getWithSession<BookingList>("/v1/bookings");
  const items = bookings?.items ?? [];
  return (
    <main className="mx-auto w-full max-w-3xl flex-1 space-y-6 px-4 py-8">
      <h1 className="text-2xl font-bold">{t("title")}</h1>
      <Card>
        <h2 className="text-lg font-semibold">{t("bookings")}</h2>
        {items.length === 0 ? (
          <p className="text-sm text-muted">{t("noBookings")}</p>
        ) : (
          <ul className="space-y-2">
            {items.map((b) => (
              <li key={b.id}>
                {b.kind} · {b.state} · {new Date(b.start).toLocaleString(locale)}
                {b.meetingUrl ? (
                  <a className="ms-2 underline" href={b.meetingUrl} target="_blank" rel="noreferrer">
                    {t("meetingLink")}
                  </a>
                ) : null}
              </li>
            ))}
          </ul>
        )}
      </Card>
    </main>
  );
}
