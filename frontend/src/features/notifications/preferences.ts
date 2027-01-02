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

/**
 * A save replaces everything, so rows this form does not edit (other channels
 * and types, quiet hours) are sent back as they were.
 */
export function toPreferences(
  choices: EmailChoices,
  stored: readonly NotificationPreference[],
): NotificationPreference[] {
  const key = (item: Pick<NotificationPreference, "type" | "channel">) => `${item.channel}:${item.type}`;
  const rows = new Map(stored.map((item) => [key(item), item]));
  for (const type of EMAIL_TYPES) {
    const row = { type, channel: "email" as const, enabled: choices[type] };
    rows.set(key(row), { ...rows.get(key(row)), ...row });
  }
  return [...rows.values()];
}
