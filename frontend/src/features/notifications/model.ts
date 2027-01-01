import type { components } from "@/shared/api/schema";

export type Notification = components["schemas"]["Notification"];
export type NotificationPage = components["schemas"]["NotificationPage"];

// The types the backend produces today, plus the reminders it documents.
const KINDS = {
  "booking.confirmed": "bookingConfirmed",
  "booking.cancelled": "bookingCancelled",
  "booking.reminder.24h": "bookingReminder",
  "booking.reminder.1h": "bookingReminder",
  "action_item.created": "actionItemCreated",
  "action_item.completed": "actionItemCompleted",
  "action_item.due": "actionItemDue",
  "review.assigned": "reviewAssigned",
  "verification.completed": "verificationCompleted",
  "mentor.approved": "mentorApproved",
  "streak.at_risk": "streakAtRisk",
  "room.session.starting": "roomStarting",
} as const;

export type NotificationKind = (typeof KINDS)[keyof typeof KINDS] | "other";

export const notificationKind = (type: string): NotificationKind =>
  Object.hasOwn(KINDS, type) ? KINDS[type as keyof typeof KINDS] : "other";

const ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** Where a notification leads, or null when there is nothing to open. */
export function notificationHref(
  { type, payload }: Pick<Notification, "type" | "payload">,
  userId: string,
): string | null {
  const bag = payload as Record<string, unknown>;
  // The payload is free-form: only a well-formed id may become part of a path.
  const id = (key: string) => {
    const value = bag[key];
    return typeof value === "string" && ID.test(value) ? value : null;
  };
  const at = (base: string, value: string | null) => (value ? `${base}/${value}` : null);

  if (type.startsWith("booking.")) {
    const base = bag.mentorId === userId ? "/mentor/bookings" : "/sessions";
    return at(base, id("bookingId"));
  }
  if (type.startsWith("action_item.")) return at("/sessions", id("bookingId"));
  if (type === "review.assigned") return at("/reviewer/assignments", id("assignmentId"));
  if (type === "verification.completed") return at("/submissions", id("submissionId"));
  if (type === "mentor.approved") return "/mentor";
  return null;
}

/** "9+" keeps the badge the same size however far behind someone is. */
export const badgeText = (unread: number) => (unread > 9 ? "9+" : String(unread));
