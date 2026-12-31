import type { components } from "@/shared/api/schema";
import { formatDay, formatTime } from "@/shared/lib/timezone";

type Schema = components["schemas"];

export const BOOKING_STATES = ["held", "confirmed", "completed", "cancelled", "no_show", "expired"] as const;
export type BookingState = (typeof BOOKING_STATES)[number];

const STATE_KEY = {
  held: "state_held",
  confirmed: "state_confirmed",
  completed: "state_completed",
  cancelled: "state_cancelled",
  no_show: "state_no_show",
  expired: "state_expired",
} as const;

export const bookingStateKey = (state: string) => STATE_KEY[state as BookingState] ?? "state_held";

export const BOOKING_KINDS = [
  "qna",
  "roadmap_review",
  "project_review",
  "cv_review",
  "mock_interview",
  "academic_help",
] as const;
export type BookingKind = (typeof BOOKING_KINDS)[number];

export const bookingKindKey = (kind: string) =>
  `kind_${(BOOKING_KINDS as readonly string[]).includes(kind) ? (kind as BookingKind) : "qna"}` as const;

const ACTION_KEY = { open: "action_open", done: "action_done", dropped: "action_dropped" } as const;

export const actionStateKey = (state: string) =>
  ACTION_KEY[state as keyof typeof ACTION_KEY] ?? "action_open";

/** Only a real provider link is offered as a room; the placeholder is not. */
export const realMeetingUrl = (value: string | null | undefined) =>
  typeof value === "string" && /^https:\/\//i.test(value) && !/meet\.example\.com/i.test(value)
    ? value
    : null;

export const openActions = (items: readonly Schema["ActionItem"][]) =>
  items.filter((item) => item.state === "open");

const HOUR = 60 * 60 * 1000;

export type BookableSlot = { start: string; minutes: 30 | 45 | 60; time: string };
export type SlotDay = { key: string; label: string; slots: BookableSlot[] };

/**
 * Free slots the server will accept (a known length, at least two hours away),
 * grouped by the student's local day.
 */
export function slotsByDay(
  slots: readonly { start: string; end: string }[],
  { locale, zone, now }: { locale: string; zone: string; now: Date },
): SlotDay[] {
  const days = new Map<string, SlotDay>();
  const earliest = now.getTime() + 2 * HOUR;
  for (const slot of [...slots].sort((a, b) => Date.parse(a.start) - Date.parse(b.start))) {
    const start = new Date(slot.start);
    const minutes = (Date.parse(slot.end) - start.getTime()) / 60_000;
    if ((minutes !== 30 && minutes !== 45 && minutes !== 60) || start.getTime() <= earliest) continue;
    const label = formatDay(start, locale, zone);
    const day = days.get(label) ?? { key: slot.start, label, slots: [] };
    day.slots.push({ start: slot.start, minutes, time: formatTime(start, locale, zone) });
    days.set(label, day);
  }
  return [...days.values()];
}

/** What the caller may do with a booking, mirroring the server's state rules. */
export function bookingPermissions(
  booking: Pick<Schema["Booking"], "state" | "start" | "mentorId" | "studentId">,
  userId: string,
  now: Date,
) {
  const isMentor = booking.mentorId === userId;
  const isStudent = booking.studentId === userId;
  const sinceStart = now.getTime() - Date.parse(booking.start);
  const confirmed = booking.state === "confirmed";
  const live = confirmed || booking.state === "held";
  return {
    isMentor,
    isStudent,
    canCancel: live,
    canComplete: confirmed && sinceStart >= 0,
    canReportNoShow: confirmed && sinceStart >= 0 && sinceStart <= 24 * HOUR,
    canEditLink: isMentor && live,
    canRate: isStudent && booking.state === "completed",
  };
}

export const isUpcoming = (booking: Pick<Schema["Booking"], "state" | "end">, now: Date) =>
  (booking.state === "confirmed" || booking.state === "held") &&
  Date.parse(booking.end) >= now.getTime();
