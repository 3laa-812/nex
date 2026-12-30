import { getLocale, getTranslations } from "next-intl/server";
import { Button, Card, Chip, EmptyState, ErrorState, Heading } from "@/shared/ui";
import { formatDayTime } from "@/shared/lib/timezone";
import { getActionItems, getBooking, getBrief, getNotes, listMentors } from "./data.server";
import { actionStateKey, bookingStateKey, openActions, realMeetingUrl } from "./model";

function Frame({ children }: { children: React.ReactNode }) {
  return <main className="mx-auto grid w-full max-w-5xl gap-8 px-4 py-8 sm:px-8">{children}</main>;
}

function Retry({ href, t }: { href: string; t: Awaited<ReturnType<typeof getTranslations>> }) {
  return (
    <ErrorState
      title={t("readFailed")}
      text={t("readFailedHint")}
      action={
        <Button size="sm" variant="secondary" asChild>
          <a href={href}>{t("retry")}</a>
        </Button>
      }
    />
  );
}

export async function MentorCatalogue() {
  const locale = await getLocale();
  const t = await getTranslations("mentoring");
  const mentors = await listMentors();
  return (
    <Frame>
      <header className="grid max-w-3xl gap-3">
        <p className="font-bold text-accent-text">{t("eyebrow")}</p>
        <Heading>{t("mentors")}</Heading>
        <p className="max-w-prose text-lg text-muted">{t("mentorsIntro")}</p>
      </header>
      {mentors.kind !== "ok" ? (
        <Retry href={`/${locale}/mentors`} t={t} />
      ) : mentors.value.items.length === 0 ? (
        <EmptyState title={t("noMentors")} text={t("noMentorsHint")} />
      ) : (
        <ul className="grid gap-4 sm:grid-cols-2">
          {mentors.value.items.map((mentor) => (
            <li key={mentor.id}>
              <Card className="grid gap-2">
                <h2 className="text-xl font-black">
                  <bdi>{mentor.name}</bdi>
                </h2>
                {mentor.headline && <p className="text-sm text-muted">{mentor.headline}</p>}
                {(mentor.topics ?? []).length > 0 && (
                  <ul className="flex flex-wrap gap-2">
                    {(mentor.topics ?? []).map((topic) => (
                      <li key={topic}>
                        <Chip tone="surface">{topic}</Chip>
                      </li>
                    ))}
                  </ul>
                )}
                <p className="text-sm text-muted">{t("mentorDetailMissing")}</p>
              </Card>
            </li>
          ))}
        </ul>
      )}
    </Frame>
  );
}

export async function MentorSession({ bookingId }: { bookingId: string }) {
  const locale = await getLocale();
  const t = await getTranslations("mentoring");
  const booking = await getBooking(bookingId);
  if (booking.kind === "missing" || booking.kind === "forbidden") {
    return (
      <Frame>
        <Heading>{t("sessionUnavailable")}</Heading>
        <EmptyState title={t("sessionUnavailable")} text={t("sessionUnavailableHint")} />
      </Frame>
    );
  }
  if (booking.kind !== "ok") {
    return (
      <Frame>
        <Heading>{t("session")}</Heading>
        <Retry href={`/${locale}/mentor/bookings/${bookingId}`} t={t} />
      </Frame>
    );
  }
  const value = booking.value;
  const [brief, notes, actions] = await Promise.all([
    getBrief(bookingId),
    getNotes(bookingId),
    getActionItems(bookingId),
  ]);
  const meeting = realMeetingUrl(value.meetingUrl);
  const items = actions.kind === "ok" ? actions.value.items : [];
  const open = openActions(items);
  return (
    <Frame>
      <header className="grid max-w-3xl gap-3">
        <p className="font-bold text-accent-text">{t("eyebrow")}</p>
        <Heading>{t("session")}</Heading>
        <p className="flex flex-wrap items-center gap-2 text-sm">
          <Chip tone="surface">{t(bookingStateKey(value.state))}</Chip>
          <span className="text-muted">{formatDayTime(value.start, locale, null)}</span>
          <span className="text-muted">{t("endsAt", { when: formatDayTime(value.end, locale, null) })}</span>
        </p>
      </header>

      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("brief")}</h2>
        {brief.kind === "ok" ? (
          <>
            {brief.value.goal && <p className="text-sm">{brief.value.goal}</p>}
            <p className="text-sm text-muted">
              {t("briefGenerated", { when: formatDayTime(brief.value.generatedAt, locale, null) })}
            </p>
            <p className="text-sm text-muted">{t("briefProgress", { count: (brief.value.roadmapProgress ?? []).length })}</p>
            <p className="text-sm text-muted">{t("briefNotes", { count: (brief.value.topicNotes ?? []).length })}</p>
            {brief.value.recentSimulation && <p className="text-sm">{t("briefSimulation")}</p>}
          </>
        ) : (
          <p className="text-sm text-muted">{t("briefUnavailable")}</p>
        )}
        {meeting ? (
          <p className="text-sm">
            <a href={meeting}>{t("join")}</a>
          </p>
        ) : (
          <p className="text-sm text-muted">{t("meetingPending")}</p>
        )}
      </Card>

      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("notes")}</h2>
        {notes.kind === "ok" ? (
          <>
            <div className="grid gap-1">
              <h3 className="text-sm font-bold">{t("mentorSummary")}</h3>
              <p className="text-sm">{notes.value.mentorSummary ?? t("noNotes")}</p>
            </div>
            <div className="grid gap-1">
              <h3 className="text-sm font-bold">{t("studentNotes")}</h3>
              <p className="text-sm">{notes.value.studentNotes ?? t("noNotes")}</p>
            </div>
            <p className="text-sm text-muted">
              {t("notesVersion", { version: notes.value.version, when: formatDayTime(notes.value.updatedAt, locale, null) })}
            </p>
          </>
        ) : (
          <p className="text-sm text-muted">{t("notesUnavailable")}</p>
        )}
      </Card>

      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("actionItems")}</h2>
        {items.length === 0 ? (
          <p className="text-sm text-muted">{t("noActionItems")}</p>
        ) : (
          <ul className="grid gap-2">
            {items.map((item) => (
              <li key={item.id} className="grid gap-1 border-s-2 border-line pe-2 ps-3">
                <span className="text-sm">{item.title}</span>
                <span className="flex flex-wrap items-center gap-2 text-sm text-muted">
                  <Chip tone="surface">{t(actionStateKey(item.state))}</Chip>
                  {item.dueAt && <span>{t("dueAt", { when: formatDayTime(item.dueAt, locale, null) })}</span>}
                </span>
              </li>
            ))}
          </ul>
        )}
        <p className="text-sm text-muted">
          {open.length > 0 ? t("openCount", { count: open.length }) : t("allDone")}
        </p>
        <p className="text-sm text-muted">{t("writesMissing")}</p>
      </Card>
    </Frame>
  );
}
