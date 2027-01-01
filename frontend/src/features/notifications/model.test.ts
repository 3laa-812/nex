import { describe, expect, it } from "vitest";
import { badgeText, notificationHref, notificationKind } from "./model";

const ID = "3f2504e0-4f89-11d3-9a0c-0305e82c3301";
const ME = "11111111-1111-4111-8111-111111111111";

describe("notificationHref", () => {
  const href = (type: string, payload: Record<string, unknown>) =>
    notificationHref({ type, payload }, ME);

  it("opens a booking on the side the reader is on", () => {
    expect(href("booking.confirmed", { bookingId: ID, mentorId: ME })).toBe(`/mentor/bookings/${ID}`);
    expect(href("booking.cancelled", { bookingId: ID, mentorId: ID })).toBe(`/sessions/${ID}`);
  });

  it("opens the thing each type is about", () => {
    expect(href("action_item.due", { bookingId: ID })).toBe(`/sessions/${ID}`);
    expect(href("review.assigned", { assignmentId: ID })).toBe(`/reviewer/assignments/${ID}`);
    expect(href("verification.completed", { submissionId: ID })).toBe(`/submissions/${ID}`);
    expect(href("mentor.approved", {})).toBe("/mentor");
  });

  it("never builds a path from a malformed id", () => {
    expect(href("verification.completed", { submissionId: "../admin" })).toBeNull();
    expect(href("booking.confirmed", {})).toBeNull();
    expect(href("something.new", { bookingId: ID })).toBeNull();
  });
});

describe("notificationKind", () => {
  it("falls back for unknown types, including object keys", () => {
    expect(notificationKind("booking.reminder.1h")).toBe("bookingReminder");
    expect(notificationKind("toString")).toBe("other");
  });
});

describe("badgeText", () => {
  it("caps the count", () => {
    expect([badgeText(3), badgeText(10)]).toEqual(["3", "9+"]);
  });
});
