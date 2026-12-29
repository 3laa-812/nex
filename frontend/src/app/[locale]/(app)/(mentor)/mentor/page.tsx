import { getLocale, getTranslations } from "next-intl/server";
import type { components } from "@/shared/api/schema";
import { requireSession } from "@/shared/auth/guards";
import { getWithSession } from "@/shared/auth/server";
import { formatDateTime } from "@/shared/lib/timezone";
import { Button, Card, Heading } from "@/shared/ui";

export const instant = false;

type BookingList = components["schemas"]["BookingListResponse"];

export default async function MentorPage() {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "mentor" });
  const states = await getTranslations({ locale, namespace: "bookingState" });
  const me = await requireSession(locale);
  const bookings = await getWithSession<BookingList>("/v1/bookings");
  const items = bookings?.items ?? [];
  return (
    <main className="mx-auto w-full max-w-3xl flex-1 space-y-6 px-4 py-8">
      <Heading>{t("title")}</Heading>
      <Card>
        <h2 className="text-lg font-bold">{t("bookings")}</h2>
        {items.length === 0 ? (
          <p className="text-sm text-muted">{t("noBookings")}</p>
        ) : (
          <ul className="space-y-2">
            {items.map((b) => (
              <li key={b.id}>
                {b.kind} · {states(b.state)} · {formatDateTime(b.start, locale, me.timezone)}
                {b.meetingUrl ? (
                  <Button asChild variant="text" className="ms-2">
                    <a href={b.meetingUrl} target="_blank" rel="noreferrer">
                      {t("meetingLink")}
                    </a>
                  </Button>
                ) : null}
              </li>
            ))}
          </ul>
        )}
      </Card>
    </main>
  );
}
