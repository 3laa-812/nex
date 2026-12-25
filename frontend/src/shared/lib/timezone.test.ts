import { describe, expect, it } from "vitest";
import { DEFAULT_ZONE, formatDateTime, isValidTimeZone, safeZone, zoneOffsetLabel } from "./timezone";

describe("timezone", () => {
  it("accepts a real zone", () => {
    expect(isValidTimeZone("Africa/Cairo")).toBe(true);
  });
  it("rejects nonsense", () => {
    expect(isValidTimeZone("Mars/Olympus")).toBe(false);
    expect(isValidTimeZone("")).toBe(false);
    expect(isValidTimeZone(null)).toBe(false);
  });
  it("falls back to Cairo", () => {
    expect(safeZone("Mars/Olympus")).toBe(DEFAULT_ZONE);
    expect(safeZone("Asia/Tokyo")).toBe("Asia/Tokyo");
  });
  it("formats in the requested zone with Latin digits in Arabic", () => {
    const out = formatDateTime("2026-12-25T18:17:00Z", "ar", "Africa/Cairo");
    expect(out).toContain("2026");
    expect(out).not.toContain("٢٠٢٦");
  });
  it("returns an empty string for an invalid date", () => {
    expect(formatDateTime("not-a-date", "en", "Africa/Cairo")).toBe("");
  });
  it("labels the offset", () => {
    expect(zoneOffsetLabel("Africa/Cairo", new Date("2026-12-25T00:00:00Z"))).toMatch(/GMT\+2/);
  });
});
