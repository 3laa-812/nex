"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import {
  cancelBooking,
  completeBooking,
  createActionItem,
  createBooking,
  createFeedback,
  putAvailability,
  putMeetingLink,
  putNotes,
  reportNoShow,
  setActionState,
  type ActionState,
  type NewBooking,
  type NewFeedback,
} from "@/shared/api/mentoring";
import { useRouter } from "@/shared/i18n/navigation";
import { useMutation } from "@/shared/lib/use-mutation";
import {
  Button,
  Checkbox,
  ChoiceGroup,
  ConfirmButton,
  Input,
  MultiChoiceGroup,
  Select,
  Textarea,
  WriteError,
} from "@/shared/ui";
import { BOOKING_KINDS, type BookingKind, type SlotDay } from "./model";

function Saved({ show }: { show: boolean }) {
  const t = useTranslations("mentoring");
  return show ? (
    <p className="nex-help" role="status">
      {t("saved")}
    </p>
  ) : null;
}

export function BookingForm({
  mentorId,
  days,
  zone,
}: {
  mentorId: string;
  days: readonly SlotDay[];
  zone: string;
}) {
  const t = useTranslations("mentoring");
  const router = useRouter();
  const [dayKey, setDayKey] = useState(days[0]?.key ?? "");
  const [start, setStart] = useState("");
  const [kind, setKind] = useState<BookingKind>("qna");
  const [topic, setTopic] = useState("");
  const { run, pending, done, failure, code } = useMutation(
    useCallback((body: NewBooking, key: string) => createBooking(body, key), []),
  );
  const day = days.find((d) => d.key === dayKey) ?? days[0];
  const slot = day?.slots.find((s) => s.start === start);

  return (
    <form
      className="grid justify-items-start gap-4"
      onSubmit={async (event) => {
        event.preventDefault();
        if (!slot) return;
        const result = await run({
          mentorId,
          start: slot.start,
          minutes: slot.minutes,
          kind,
          topic: topic.trim() || undefined,
        });
        if (result?.ok) router.push(`/sessions/${result.value.id}`);
        // Someone else took the time: fetch the list again.
        else if (result && result.reason === "conflict") {
          setStart("");
          router.refresh();
        }
      }}
    >
      <ChoiceGroup
        legend={t("pickDay")}
        options={days.map((d) => ({ value: d.key, label: d.label }))}
        value={day?.key}
        onChange={(next) => {
          setDayKey(next);
          setStart("");
        }}
      />
      <ChoiceGroup
        legend={t("pickTime", { zone })}
        options={(day?.slots ?? []).map((s) => ({
          value: s.start,
          label: t("slotOption", { time: s.time, minutes: s.minutes }),
        }))}
        value={start || null}
        onChange={setStart}
      />
      <Select
        label={t("sessionKind")}
        options={BOOKING_KINDS.map((value) => ({ value, label: t(`kind_${value}`) }))}
        value={kind}
        onChange={(event) => setKind(event.target.value as BookingKind)}
      />
      <Textarea
        label={t("topic")}
        help={t("topicHelp")}
        rows={3}
        maxLength={500}
        value={topic}
        onChange={(event) => setTopic(event.target.value)}
      />
      <Button type="submit" size="sm" loading={pending || done} disabled={!slot}>
        {t("book")}
      </Button>
      <WriteError failure={failure} code={code} />
    </form>
  );
}

export function SessionControls({
  bookingId,
  canCancel,
  canComplete,
  canReportNoShow,
}: {
  bookingId: string;
  canCancel: boolean;
  canComplete: boolean;
  canReportNoShow: boolean;
}) {
  const t = useTranslations("mentoring");
  const router = useRouter();
  const cancel = useMutation(useCallback((id: string, key: string) => cancelBooking(id, key), []));
  const complete = useMutation(useCallback((id: string) => completeBooking(id), []));
  const noShow = useMutation(useCallback((id: string) => reportNoShow(id), []));
  const busy = cancel.pending || complete.pending || noShow.pending;
  const after = async (write: Promise<{ ok: boolean } | null>) => {
    if ((await write)?.ok) router.refresh();
  };

  return (
    <div className="grid justify-items-start gap-3">
      {canComplete && (
        <ConfirmButton
          label={t("markComplete")}
          confirmLabel={t("confirmComplete")}
          dismissLabel={t("keep")}
          warning={t("completeWarning")}
          pending={complete.pending}
          disabled={busy}
          onConfirm={() => after(complete.run(bookingId))}
        />
      )}
      {canReportNoShow && (
        <ConfirmButton
          label={t("reportNoShow")}
          confirmLabel={t("confirmNoShow")}
          dismissLabel={t("keep")}
          warning={t("noShowWarning")}
          pending={noShow.pending}
          disabled={busy}
          onConfirm={() => after(noShow.run(bookingId))}
        />
      )}
      {canCancel && (
        <ConfirmButton
          label={t("cancelSession")}
          confirmLabel={t("confirmCancel")}
          dismissLabel={t("keep")}
          warning={t("cancelWarning")}
          pending={cancel.pending}
          disabled={busy}
          onConfirm={() => after(cancel.run(bookingId))}
        />
      )}
      <WriteError failure={cancel.failure} code={cancel.code} />
      <WriteError failure={complete.failure} code={complete.code} />
      <WriteError failure={noShow.failure} code={noShow.code} />
    </div>
  );
}

export function MeetingLinkForm({ bookingId, current }: { bookingId: string; current: string }) {
  const t = useTranslations("mentoring");
  const router = useRouter();
  const [url, setUrl] = useState(current);
  const { run, pending, done, failure, code } = useMutation(
    useCallback((value: string) => putMeetingLink(bookingId, value), [bookingId]),
  );
  return (
    <form
      className="grid justify-items-start gap-3"
      onSubmit={async (event) => {
        event.preventDefault();
        if ((await run(url.trim()))?.ok) router.refresh();
      }}
    >
      <Input
        label={t("meetingLink")}
        help={t("meetingLinkHelp")}
        type="url"
        ltrData
        value={url}
        onChange={(event) => setUrl(event.target.value)}
      />
      <Button type="submit" size="sm" variant="secondary" loading={pending} disabled={!url.trim().startsWith("https://")}>
        {t("saveLink")}
      </Button>
      <Saved show={done} />
      <WriteError failure={failure} code={code} />
    </form>
  );
}

/** Each participant writes only their own field; `version` guards overwrites. */
export function NotesForm({
  bookingId,
  field,
  label,
  initial,
  version,
}: {
  bookingId: string;
  field: "mentorSummary" | "studentNotes";
  label: string;
  initial: string;
  version: number;
}) {
  const t = useTranslations("mentoring");
  const router = useRouter();
  const [text, setText] = useState(initial);
  const { run, pending, done, failure, code } = useMutation(
    useCallback(
      (input: { text: string; version: number }) =>
        putNotes(bookingId, { [field]: input.text }, input.version),
      [bookingId, field],
    ),
  );
  return (
    <form
      className="grid justify-items-start gap-3"
      onSubmit={async (event) => {
        event.preventDefault();
        const result = await run({ text, version });
        // On a conflict the new version is fetched and the typed text is kept.
        if (result?.ok || (result && result.reason === "conflict")) router.refresh();
      }}
    >
      <Textarea
        label={label}
        help={t("notesHelp")}
        rows={4}
        maxLength={4000}
        value={text}
        onChange={(event) => setText(event.target.value)}
      />
      <Button type="submit" size="sm" variant="secondary" loading={pending}>
        {t("saveNotes")}
      </Button>
      <Saved show={done} />
      <WriteError failure={failure} code={code} />
    </form>
  );
}

export function ActionItemForm({ bookingId }: { bookingId: string }) {
  const t = useTranslations("mentoring");
  const router = useRouter();
  const [title, setTitle] = useState("");
  const [due, setDue] = useState("");
  const { run, pending, failure, code } = useMutation(
    useCallback(
      (body: { title: string; dueAt?: string }) => createActionItem(bookingId, body),
      [bookingId],
    ),
  );
  return (
    <form
      className="grid justify-items-start gap-3"
      onSubmit={async (event) => {
        event.preventDefault();
        if (!title.trim()) return;
        const result = await run({
          title: title.trim(),
          dueAt: due ? new Date(`${due}T12:00:00Z`).toISOString() : undefined,
        });
        if (result?.ok) {
          setTitle("");
          setDue("");
        }
        // This write has no idempotency key, so show what is really there.
        if (result?.ok || (result && result.unknown)) router.refresh();
      }}
    >
      <Input label={t("newItem")} value={title} maxLength={200} onChange={(e) => setTitle(e.target.value)} />
      <Input label={t("dueDate")} type="date" ltrData value={due} onChange={(e) => setDue(e.target.value)} />
      <Button type="submit" size="sm" variant="secondary" loading={pending} disabled={!title.trim()}>
        {t("addItem")}
      </Button>
      <WriteError failure={failure} code={code} />
    </form>
  );
}

export function ActionItemToggle({ itemId, done }: { itemId: string; done: boolean }) {
  const t = useTranslations("mentoring");
  const router = useRouter();
  const { run, pending, failure, code } = useMutation(
    useCallback((state: ActionState) => setActionState(itemId, state), [itemId]),
  );
  return (
    <div className="grid justify-items-start gap-1">
      <Checkbox
        label={t("itemDone")}
        checked={done}
        disabled={pending}
        onChange={async (event) => {
          if ((await run(event.target.checked ? "done" : "open"))?.ok) router.refresh();
        }}
      />
      <WriteError failure={failure} code={code} />
    </div>
  );
}

const RATINGS = ["1", "2", "3", "4", "5"] as const;

export function FeedbackForm({ bookingId }: { bookingId: string }) {
  const t = useTranslations("mentoring");
  const router = useRouter();
  const [rating, setRating] = useState<(typeof RATINGS)[number] | null>(null);
  const [rebook, setRebook] = useState(false);
  const [comment, setComment] = useState("");
  const { run, pending, done, failure, code } = useMutation(
    useCallback((body: NewFeedback) => createFeedback(bookingId, body), [bookingId]),
  );
  return (
    <form
      className="grid justify-items-start gap-3"
      onSubmit={async (event) => {
        event.preventDefault();
        if (!rating) return;
        const result = await run({
          rating: Number(rating),
          wouldRebook: rebook,
          comment: comment.trim() || undefined,
        });
        if (result?.ok) router.refresh();
      }}
    >
      <ChoiceGroup
        legend={t("rating")}
        options={RATINGS.map((value) => ({ value, label: value }))}
        value={rating}
        onChange={setRating}
      />
      <Checkbox label={t("wouldRebook")} checked={rebook} onChange={(e) => setRebook(e.target.checked)} />
      <Textarea label={t("comment")} rows={3} maxLength={1000} value={comment} onChange={(e) => setComment(e.target.value)} />
      <p className="nex-help">{t("ratingFinal")}</p>
      <Button type="submit" size="sm" loading={pending || done} disabled={!rating}>
        {t("sendRating")}
      </Button>
      <WriteError failure={failure} code={code} />
    </form>
  );
}

// 0 is Sunday, as the backend counts. Listed from Saturday, the local week start.
const WEEKDAYS = ["6", "0", "1", "2", "3", "4", "5"] as const;
const LENGTHS = ["30", "45", "60"] as const;

export function AvailabilityForm({ zone }: { zone: string }) {
  const t = useTranslations("mentoring");
  const [days, setDays] = useState<(typeof WEEKDAYS)[number][]>([]);
  const [from, setFrom] = useState("18:00");
  const [to, setTo] = useState("20:00");
  const [length, setLength] = useState<(typeof LENGTHS)[number]>("30");
  const { run, pending, done, failure, code } = useMutation(
    useCallback((input: { days: string[]; from: string; to: string; length: string }) =>
      putAvailability(
        input.days.map((day) => ({
          weekday: Number(day),
          startTime: input.from,
          endTime: input.to,
          tz: zone,
          slotMinutes: Number(input.length),
          active: true,
        })),
      ), [zone]),
  );
  const valid = days.length > 0 && from !== "" && to > from;
  return (
    <div className="grid justify-items-start gap-4">
      <MultiChoiceGroup
        legend={t("weekdays")}
        options={WEEKDAYS.map((value) => ({ value, label: t(`day_${value}`) }))}
        value={days}
        onChange={setDays}
      />
      <Input label={t("from", { zone })} type="time" ltrData value={from} onChange={(e) => setFrom(e.target.value)} />
      <Input
        label={t("to")}
        type="time"
        ltrData
        value={to}
        onChange={(e) => setTo(e.target.value)}
        error={to <= from ? t("toAfterFrom") : undefined}
      />
      <ChoiceGroup
        legend={t("slotLength")}
        options={LENGTHS.map((value) => ({ value, label: t("minutes", { minutes: Number(value) }) }))}
        value={length}
        onChange={setLength}
      />
      <ConfirmButton
        label={t("saveHours")}
        confirmLabel={t("replaceHours")}
        dismissLabel={t("keep")}
        warning={t("hoursWarning")}
        pending={pending}
        disabled={!valid || pending}
        onConfirm={() => run({ days, from, to, length })}
      />
      <Saved show={done} />
      <WriteError failure={failure} code={code} />
    </div>
  );
}
