import type { NotificationPreference } from "@/shared/api/notifications";

/** The types the backend emails by default (domain rules §11). */
export const EMAIL_TYPES = [
  "booking.confirmed",
  "booking.cancelled",
  "review.assigned",
  "verification.completed",
  "mentor.approved",
] as const;

export type EmailChoices = Record<(typeof EMAIL_TYPES)[number], boolean>;

/** What applies given the stored rows: anything not stored keeps its default, on. */
export function emailChoices(stored: readonly NotificationPreference[]): EmailChoices {
  return Object.fromEntries(
    EMAIL_TYPES.map((type) => {
      const row = stored.find((item) => item.type === type && item.channel === "email");
      return [type, row?.enabled ?? true];
    }),
  ) as EmailChoices;
}

export const toPreferences = (choices: EmailChoices): NotificationPreference[] =>
  EMAIL_TYPES.map((type) => ({ type, channel: "email", enabled: choices[type] }));
