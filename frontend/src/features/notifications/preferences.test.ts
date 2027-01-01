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

  it("sends every email type, because a save replaces everything", () => {
    const items = toPreferences(emailChoices([]));
    expect(items.map((item) => item.type)).toEqual([...EMAIL_TYPES]);
    expect(items.every((item) => item.channel === "email" && item.enabled)).toBe(true);
  });
});
