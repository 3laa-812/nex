import type { components } from "@/shared/api/schema";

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

const ACTION_KEY = { open: "action_open", done: "action_done", dropped: "action_dropped" } as const;

export const actionStateKey = (state: string) =>
  ACTION_KEY[state as keyof typeof ACTION_KEY] ?? "action_open";

export const isId = (value: string): boolean =>
  /^[\da-f]{8}-[\da-f]{4}-[\da-f]{4}-[\da-f]{4}-[\da-f]{12}$/i.test(value);

/** Only a real provider link is offered as a room; the placeholder is not. */
export const realMeetingUrl = (value: string | null | undefined) =>
  typeof value === "string" && /^https:\/\//i.test(value) && !/meet\.example\.com/i.test(value)
    ? value
    : null;

export const openActions = (items: readonly Schema["ActionItem"][]) =>
  items.filter((item) => item.state === "open");
