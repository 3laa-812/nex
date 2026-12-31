import { getLocale, getTranslations } from "next-intl/server";
import { requireSession } from "@/shared/auth/guards";
import { Button, Card, Chip, EmptyState, MentorRow, PageHeader, PageShell, RetryState } from "@/shared/ui";
import { formatDayTime } from "@/shared/lib/timezone";
import { getActionItems, getBooking, getBrief, getNotes, listMentors } from "./data.server";
import { actionStateKey, bookingStateKey, openActions, realMeetingUrl } from "./model";

export async function MentorCatalogue() {
  const t = await getTranslations("mentoring");
  const mentors = await listMentors();
  return (
    <PageShell>
      <PageHeader eyebrow={t("eyebrow")} title={t("mentors")} summary={t("mentorsIntro")} />
      {mentors.kind !== "ok" ? (
        <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
      ) : mentors.value.items.length === 0 ? (
        <EmptyState title={t("noMentors")} text={t("noMentorsHint")} />
      ) : (
        <ul className="grid gap-6 sm:grid-cols-2">
          {mentors.value.items.map((mentor) => (
            <li key={mentor.id} className="grid content-start gap-3">
              <MentorRow
                name={mentor.name ?? t("mentorRole")}
                role={mentor.headline ?? t("mentorRole")}
                session={(mentor.topics ?? []).join(" · ")}
              />
            </li>
          ))}
        </ul>
      )}
    </PageShell>
  );
}

export async function MentorSession({ bookingId }: { bookingId: string }) {
  const locale = await getLocale();
  const [me, t, booking] = await Promise.all([
    requireSession(locale),
    getTranslations("mentoring"),
    getBooking(bookingId),
  ]);
  const when = (at: string) => formatDayTime(at, locale, me.timezone);
  if (booking.kind === "missing" || booking.kind === "forbidden") {
    return (
      <PageShell>
        <EmptyState title={t("sessionUnavailable")} text={t("sessionUnavailableHint")} />
      </PageShell>
    );
  }
  if (booking.kind !== "ok") {
    return (
      <PageShell>
        <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
      </PageShell>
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
    <PageShell>
      <PageHeader eyebrow={t("eyebrow")} title={t("session")}>
        <p className="m-0 flex flex-wrap items-center gap-2 text-sm">
          <Chip>{t(bookingStateKey(value.state))}</Chip>
          <span className="text-muted">{when(value.start)}</span>
          <span className="text-muted">{t("endsAt", { when: when(value.end) })}</span>
        </p>
      </PageHeader>

      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("brief")}</h2>
        {brief.kind === "ok" ? (
          <>
            {brief.value.goal && <p className="text-sm">{brief.value.goal}</p>}
            <p className="text-sm text-muted">
              {t("briefGenerated", { when: when(brief.value.generatedAt) })}
            </p>
            <p className="text-sm text-muted">{t("briefProgress", { count: (brief.value.roadmapProgress ?? []).length })}</p>
            <p className="text-sm text-muted">{t("briefNotes", { count: (brief.value.topicNotes ?? []).length })}</p>
            {brief.value.recentSimulation && <p className="text-sm">{t("briefSimulation")}</p>}
          </>
        ) : (
          <p className="text-sm text-muted">{t("briefUnavailable")}</p>
        )}
        {meeting ? (
          <Button size="sm" asChild className="justify-self-start">
            <a href={meeting} target="_blank" rel="noreferrer noopener">
              {t("join")}
            </a>
          </Button>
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
              {t("notesVersion", { version: notes.value.version, when: when(notes.value.updatedAt) })}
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
                  {item.dueAt && <span>{t("dueAt", { when: when(item.dueAt) })}</span>}
                </span>
              </li>
            ))}
          </ul>
        )}
        <p className="text-sm text-muted">
          {open.length > 0 ? t("openCount", { count: open.length }) : t("allDone")}
        </p>
      </Card>
    </PageShell>
  );
}
