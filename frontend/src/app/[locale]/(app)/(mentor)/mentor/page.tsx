import { getLocale, getTranslations } from "next-intl/server";
import type { components } from "@/shared/api/schema";
import { readSession } from "@/shared/api/read.server";
import { requireSession } from "@/shared/auth/guards";
import { Link } from "@/shared/i18n/navigation";
import { formatDayTime } from "@/shared/lib/timezone";
import { Button, Card, Chip, EmptyState, PageHeader, PageShell, RetryState } from "@/shared/ui";

export const instant = false;

type BookingList = components["schemas"]["BookingListResponse"];

export default async function MentorPage() {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "mentor" });
  const states = await getTranslations({ locale, namespace: "bookingState" });
  const me = await requireSession(locale);
  const bookings = await readSession<BookingList>("/v1/bookings");
  return (
    <PageShell narrow>
      <PageHeader title={t("title")} summary={t("bookings")} />
      {bookings.kind !== "ok" ? (
        <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
      ) : bookings.value.items.length === 0 ? (
        <EmptyState title={t("noBookings")} text={t("noBookingsHint")} />
      ) : (
        <ul className="grid gap-4">
          {bookings.value.items.map((booking) => (
            <li key={booking.id}>
              <Card className="grid gap-3">
                <span className="flex flex-wrap items-center gap-2 text-sm">
                  <Chip>{states(booking.state)}</Chip>
                  <span>{t(booking.kind === "mock_interview" ? "mockInterview" : "session")}</span>
                  <span className="text-muted">{formatDayTime(booking.start, locale, me.timezone)}</span>
                </span>
                <span className="flex flex-wrap gap-3">
                  <Button size="sm" asChild>
                    <Link href={`/mentor/bookings/${booking.id}`}>{t("openSession")}</Link>
                  </Button>
                  {booking.meetingUrl && (
                    <Button size="sm" variant="secondary" asChild>
                      <a href={booking.meetingUrl} target="_blank" rel="noreferrer noopener">
                        {t("meetingLink")}
                      </a>
                    </Button>
                  )}
                </span>
              </Card>
            </li>
          ))}
        </ul>
      )}
    </PageShell>
  );
}
