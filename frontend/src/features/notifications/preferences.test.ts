import { describe, expect, it } from "vitest";
import { EMAIL_TYPES, emailChoices, toPreferences } from "./preferences";

describe("email preferences", () => {
  it("keeps the default for anything not stored", () => {
    const choices = emailChoices([
      { type: "booking.confirmed", channel: "email", enabled: false },
      { type: "booking.cancelled", channel: "push", enabled: false },
    ]);
    expect(choices["booking.confirmed"]).toBe(false);
    expect(choices["booking.cancelled"]).toBe(true);
  });

  it("sends every email type", () => {
    const items = toPreferences(emailChoices([]), []);
    expect(items.map((item) => item.type)).toEqual([...EMAIL_TYPES]);
    expect(items.every((item) => item.channel === "email" && item.enabled)).toBe(true);
  });

  it("keeps rows and quiet hours it does not edit, because a save replaces everything", () => {
    const stored = [
      { type: "booking.confirmed", channel: "push" as const, enabled: false },
      { type: "booking.confirmed", channel: "email" as const, enabled: true, quietStart: "22:00", quietEnd: "07:00" },
    ];
    const items = toPreferences({ ...emailChoices(stored), "booking.confirmed": false }, stored);
    expect(items).toContainEqual(stored[0]);
    expect(items).toContainEqual({ ...stored[1], enabled: false });
  });
});
