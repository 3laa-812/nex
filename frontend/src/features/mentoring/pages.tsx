import { getLocale, getTranslations } from "next-intl/server";
import { requireSession } from "@/shared/auth/guards";
import { Link } from "@/shared/i18n/navigation";
import { isId } from "@/shared/lib/ids";
import { formatDayTime, safeZone } from "@/shared/lib/timezone";
import {
  Button,
  Card,
  Chip,
  EmptyState,
  MentorRow,
  PageHeader,
  PageShell,
  RetryState,
} from "@/shared/ui";
import {
  ActionItemForm,
  ActionItemToggle,
  AvailabilityForm,
  BookingForm,
  FeedbackForm,
  MeetingLinkForm,
  NotesForm,
  SessionControls,
} from "./actions";
import {
  getActionItems,
  getAvailability,
  getBooking,
  getBrief,
  getFeedback,
  getNotes,
  listMentors,
  listMyBookings,
} from "./data.server";
import {
  actionStateKey,
  bookingKindKey,
  bookingPermissions,
  bookingStateKey,
  isUpcoming,
  openActions,
  realMeetingUrl,
  slotsByDay,
} from "./model";

const WINDOW_DAYS = 14;

export async function MentorCatalogue() {
  const t = await getTranslations("mentoring");
  const mentors = await listMentors();
  return (
    <PageShell>
      <PageHeader eyebrow={t("eyebrow")} title={t("mentors")} summary={t("mentorsIntro")}>
        <Button size="sm" variant="secondary" asChild className="justify-self-start">
          <Link href="/sessions">{t("mySessions")}</Link>
        </Button>
      </PageHeader>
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
                action={
                  <Button size="sm" asChild>
                    <Link href={`/mentors/${mentor.id}`}>{t("seeTimes")}</Link>
                  </Button>
                }
              />
            </li>
          ))}
        </ul>
      )}
    </PageShell>
  );
}

export async function MentorBooking({ mentorId }: { mentorId: string }) {
  const locale = await getLocale();
  const [me, t] = await Promise.all([requireSession(locale), getTranslations("mentoring")]);
  const back = (
    <Button size="sm" variant="secondary" asChild className="justify-self-start">
      <Link href="/mentors">{t("backToMentors")}</Link>
    </Button>
  );
  if (!isId(mentorId) || mentorId === me.id) {
    return (
      <PageShell narrow>
        <EmptyState title={t("mentorUnavailable")} text={t("mentorUnavailableHint")} action={back} />
      </PageShell>
    );
  }
  const now = new Date();
  const [mentors, availability] = await Promise.all([
    listMentors(),
    getAvailability(mentorId, now, new Date(now.getTime() + WINDOW_DAYS * 24 * 60 * 60 * 1000)),
  ]);
  const mentor =
    mentors.kind === "ok" ? mentors.value.items.find((item) => item.id === mentorId) : undefined;
  const zone = safeZone(me.timezone);
  const days =
    availability.kind === "ok" ? slotsByDay(availability.value.items, { locale, zone, now }) : [];
  return (
    <PageShell narrow>
      <PageHeader
        eyebrow={t("eyebrow")}
        title={<bdi>{mentor?.name ?? t("mentorRole")}</bdi>}
        summary={mentor?.headline}
      />
      <Card className="grid gap-4">
        <h2 className="m-0 text-lg font-bold">{t("bookTitle")}</h2>
        {availability.kind !== "ok" ? (
          <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
        ) : days.length === 0 ? (
          <p className="text-sm text-muted">{t("noSlots", { days: WINDOW_DAYS })}</p>
        ) : (
          <BookingForm mentorId={mentorId} days={days} zone={zone} />
        )}
      </Card>
      {back}
    </PageShell>
  );
}

/** The caller's bookings. `asMentor` narrows the list to the sessions they give. */
export async function SessionList({
  asMentor = false,
  cursor,
}: {
  asMentor?: boolean;
  cursor?: string;
}) {
  const locale = await getLocale();
  const [me, t, bookings] = await Promise.all([
    requireSession(locale),
    getTranslations("mentoring"),
    listMyBookings(cursor),
  ]);
  const base = asMentor ? "/mentor/bookings" : "/sessions";
  const now = new Date();
  const items =
    bookings.kind === "ok"
      ? bookings.value.items.filter((item) => !asMentor || item.mentorId === me.id)
      : [];
  // Soonest first for what is coming, latest first for what is over.
  const byStart = [...items].sort((a, b) => Date.parse(a.start) - Date.parse(b.start));
  const groups = [
    { title: t("upcoming"), items: byStart.filter((b) => isUpcoming(b, now)) },
    { title: t("past"), items: byStart.filter((b) => !isUpcoming(b, now)).reverse() },
  ].filter((group) => group.items.length > 0);
  const next = bookings.kind === "ok" ? bookings.value.nextCursor : null;

  return (
    <PageShell narrow>
      <PageHeader
        eyebrow={t("eyebrow")}
        title={asMentor ? t("workspace") : t("mySessions")}
        summary={t("zoneNote", { zone: safeZone(me.timezone) })}
      />
      {bookings.kind !== "ok" ? (
        <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
      ) : items.length === 0 ? (
        <EmptyState
          title={t("noSessions")}
          text={asMentor ? t("noSessionsMentor") : t("noSessionsStudent")}
          action={
            asMentor ? undefined : (
              <Button size="sm" asChild>
                <Link href="/mentors">{t("findMentor")}</Link>
              </Button>
            )
          }
        />
      ) : (
        groups.map((group) => (
          <section key={group.title} className="grid gap-4">
            <h2 className="m-0 text-lg font-bold">{group.title}</h2>
            <ul className="grid gap-4">
              {group.items.map((booking) => (
                <li key={booking.id}>
                  <Card className="grid justify-items-start gap-3">
                    <span className="flex flex-wrap items-center gap-2 text-sm">
                      <Chip>{t(bookingStateKey(booking.state))}</Chip>
                      <span>{t(bookingKindKey(booking.kind))}</span>
                      <span className="text-muted">
                        {formatDayTime(booking.start, locale, me.timezone)}
                      </span>
                      {!asMentor && booking.mentorId === me.id && (
                        <span className="text-muted">{t("youMentor")}</span>
                      )}
                    </span>
                    <Button size="sm" variant="secondary" asChild>
                      <Link href={`${base}/${booking.id}`}>{t("openSession")}</Link>
                    </Button>
                  </Card>
                </li>
              ))}
            </ul>
          </section>
        ))
      )}
      {next && (
        <Button size="sm" variant="secondary" asChild className="justify-self-start">
          <Link href={`${asMentor ? "/mentor" : "/sessions"}?cursor=${encodeURIComponent(next)}`}>
            {t("older")}
          </Link>
        </Button>
      )}
      {asMentor && (
        <Card className="grid gap-4">
          <h2 className="m-0 text-lg font-bold">{t("hoursTitle")}</h2>
          <AvailabilityForm zone={safeZone(me.timezone)} />
        </Card>
      )}
    </PageShell>
  );
}

export async function SessionDetail({
  bookingId,
  backHref,
}: {
  bookingId: string;
  backHref: "/sessions" | "/mentor";
}) {
  const locale = await getLocale();
  const [me, t] = await Promise.all([requireSession(locale), getTranslations("mentoring")]);
  const when = (at: string) => formatDayTime(at, locale, me.timezone);
  const booking = isId(bookingId) ? await getBooking(bookingId) : { kind: "missing" as const };
  if (booking.kind === "missing" || booking.kind === "forbidden") {
    return (
      <PageShell narrow>
        <EmptyState title={t("sessionUnavailable")} text={t("sessionUnavailableHint")} />
      </PageShell>
    );
  }
  if (booking.kind !== "ok") {
    return (
      <PageShell narrow>
        <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
      </PageShell>
    );
  }
  const value = booking.value;
  const can = bookingPermissions(value, me.id, new Date());
  const [brief, notes, actions, feedback] = await Promise.all([
    can.isMentor ? getBrief(bookingId) : null,
    getNotes(bookingId),
    getActionItems(bookingId),
    value.state === "completed" ? getFeedback(bookingId) : null,
  ]);
  const meeting = realMeetingUrl(value.meetingUrl);
  const items = actions.kind === "ok" ? actions.value : [];
  const open = openActions(items);
  const mine = can.isMentor ? "mentorSummary" : "studentNotes";
  const theirs = can.isMentor ? "studentNotes" : "mentorSummary";
  const rating = feedback?.kind === "ok" ? feedback.value[0] : undefined;

  return (
    <PageShell narrow>
      <PageHeader eyebrow={t("eyebrow")} title={t(bookingKindKey(value.kind))}>
        <p className="m-0 flex flex-wrap items-center gap-2 text-sm">
          <Chip>{t(bookingStateKey(value.state))}</Chip>
          <span className="text-muted">{when(value.start)}</span>
          <span className="text-muted">{t("endsAt", { when: when(value.end) })}</span>
        </p>
      </PageHeader>

      <Card className="grid justify-items-start gap-4">
        <h2 className="m-0 text-lg font-bold">{t("meeting")}</h2>
        {meeting && (value.state === "confirmed" || value.state === "held") ? (
          <Button size="sm" asChild>
            <a href={meeting} target="_blank" rel="noreferrer noopener">
              {t("join")}
            </a>
          </Button>
        ) : (
          <p className="text-sm text-muted">{t("noMeeting")}</p>
        )}
        {can.canEditLink && <MeetingLinkForm bookingId={bookingId} current={meeting ?? ""} />}
        <SessionControls
          bookingId={bookingId}
          canCancel={can.canCancel}
          canComplete={can.canComplete}
          canReportNoShow={can.canReportNoShow}
        />
      </Card>

      {brief && (
        <Card className="grid gap-2">
          <h2 className="m-0 text-lg font-bold">{t("brief")}</h2>
          {brief.kind === "ok" ? (
            <>
              {brief.value.goal && <p className="text-sm">{brief.value.goal}</p>}
              <p className="text-sm text-muted">
                {t("briefGenerated", { when: when(brief.value.generatedAt) })}
              </p>
              <p className="text-sm text-muted">
                {t("briefProgress", { count: (brief.value.roadmapProgress ?? []).length })}
              </p>
              <p className="text-sm text-muted">
                {t("briefNotes", { count: (brief.value.topicNotes ?? []).length })}
              </p>
              {brief.value.recentSimulation && <p className="text-sm">{t("briefSimulation")}</p>}
            </>
          ) : (
            <p className="text-sm text-muted">{t("briefUnavailable")}</p>
          )}
        </Card>
      )}

      <Card className="grid gap-4">
        <h2 className="m-0 text-lg font-bold">{t("notes")}</h2>
        {notes.kind === "ok" ? (
          <>
            <div className="grid gap-1">
              <h3 className="m-0 text-sm font-bold">{t(theirs)}</h3>
              <p className="text-sm whitespace-pre-line" dir="auto">
                {notes.value[theirs] || t("noNotes")}
              </p>
            </div>
            <NotesForm
              bookingId={bookingId}
              field={mine}
              label={t(mine)}
              initial={notes.value[mine] ?? ""}
              version={notes.value.version}
            />
          </>
        ) : (
          <p className="text-sm text-muted">{t("notesUnavailable")}</p>
        )}
      </Card>

      <Card className="grid gap-4">
        <h2 className="m-0 text-lg font-bold">{t("actionItems")}</h2>
        {actions.kind !== "ok" ? (
          <p className="text-sm text-muted">{t("actionsUnavailable")}</p>
        ) : items.length === 0 ? (
          <p className="text-sm text-muted">{t("noActionItems")}</p>
        ) : (
          <>
            <ul className="grid gap-3">
              {items.map((item) => (
                <li key={item.id} className="grid gap-1 border-s-2 border-line pe-2 ps-3">
                  <bdi className="text-sm">{item.title}</bdi>
                  <span className="flex flex-wrap items-center gap-2 text-sm text-muted">
                    <Chip tone="surface">{t(actionStateKey(item.state))}</Chip>
                    {item.dueAt && <span>{t("dueAt", { when: when(item.dueAt) })}</span>}
                  </span>
                  {item.state !== "dropped" && (
                    <ActionItemToggle itemId={item.id} done={item.state === "done"} />
                  )}
                </li>
              ))}
            </ul>
            <p className="text-sm text-muted">
              {open.length > 0 ? t("openCount", { count: open.length }) : t("allDone")}
            </p>
          </>
        )}
        {can.isMentor && <ActionItemForm bookingId={bookingId} />}
      </Card>

      {feedback && (
        <Card className="grid gap-3">
          <h2 className="m-0 text-lg font-bold">{t("ratingTitle")}</h2>
          {feedback.kind !== "ok" ? (
            <p className="text-sm text-muted">{t("ratingUnavailable")}</p>
          ) : rating ? (
            <>
              <p className="text-sm">{t("ratingValue", { rating: rating.rating })}</p>
              {rating.comment && (
                <p className="text-sm" dir="auto">
                  {rating.comment}
                </p>
              )}
            </>
          ) : can.canRate ? (
            <FeedbackForm bookingId={bookingId} />
          ) : (
            <p className="text-sm text-muted">{t("noRating")}</p>
          )}
        </Card>
      )}

      <Button size="sm" variant="secondary" asChild className="justify-self-start">
        <Link href={backHref}>{t("backToSessions")}</Link>
      </Button>
    </PageShell>
  );
}
