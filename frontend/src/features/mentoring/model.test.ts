import { describe, expect, it } from "vitest";
import { bookingPermissions, realMeetingUrl, slotsByDay } from "./model";

const now = new Date("2027-01-01T10:00:00Z");
const slot = (start: string, minutes: number) => ({
  start,
  end: new Date(Date.parse(start) + minutes * 60_000).toISOString(),
});

describe("slotsByDay", () => {
  const options = { locale: "en", zone: "Africa/Cairo", now };
  it("groups by the reader's day, not the UTC day", () => {
    // 22:30 UTC is already the next day in Cairo.
    const days = slotsByDay(
      [slot("2027-01-02T22:30:00Z", 30), slot("2027-01-02T12:00:00Z", 30)],
      options,
    );
    expect(days).toHaveLength(2);
    expect(days[0].label).toContain("2 January");
    expect(days[1].label).toContain("3 January");
  });
  it("drops slots the server would refuse", () => {
    const days = slotsByDay(
      [slot("2027-01-01T11:00:00Z", 30), slot("2027-01-02T12:00:00Z", 20)],
      options,
    );
    expect(days).toEqual([]);
  });
});

describe("bookingPermissions", () => {
  const booking = {
    state: "confirmed" as const,
    start: "2027-01-01T09:00:00Z",
    mentorId: "m",
    studentId: "s",
  };
  it("offers completion and no-show only once the session has started", () => {
    expect(bookingPermissions(booking, "s", now)).toMatchObject({
      canCancel: true,
      canComplete: true,
      canReportNoShow: true,
    });
    const early = bookingPermissions(booking, "s", new Date("2027-01-01T08:00:00Z"));
    expect(early).toMatchObject({ canComplete: false, canReportNoShow: false });
  });
  it("closes the no-show window after a day", () => {
    const late = bookingPermissions(booking, "s", new Date("2027-01-02T10:00:00Z"));
    expect(late.canReportNoShow).toBe(false);
  });
  it("lets only the student rate, and only a completed session", () => {
    const done = { ...booking, state: "completed" as const };
    expect(bookingPermissions(done, "s", now).canRate).toBe(true);
    expect(bookingPermissions(done, "m", now).canRate).toBe(false);
    expect(bookingPermissions(booking, "s", now).canRate).toBe(false);
  });
});

describe("realMeetingUrl", () => {
  it("refuses the placeholder and plain http", () => {
    expect(realMeetingUrl("https://meet.example.com/x")).toBeNull();
    expect(realMeetingUrl("http://meet.google.com/x")).toBeNull();
    expect(realMeetingUrl("https://meet.google.com/x")).toBe("https://meet.google.com/x");
  });
});
