import { describe, expect, it } from "vitest";
import { ACCESS_COOKIE, clearedCookies, REFRESH_COOKIE, sessionCookies } from "./tokens";

const tokens = {
  accessToken: "at-value",
  accessExpiresAt: "2026-12-24T00:15:00.000Z",
  refreshToken: "rt-value",
  refreshExpiresAt: "2027-01-23T00:00:00.000Z",
};

describe("session cookies", () => {
  it("never exposes a token to JavaScript", () => {
    for (const cookie of sessionCookies(tokens, "production")) {
      expect(cookie.options.httpOnly).toBe(true);
      expect(cookie.options.sameSite).toBe("lax");
      expect(cookie.options.path).toBe("/");
    }
  });

  it("is Secure in production and not in development", () => {
    expect(sessionCookies(tokens, "production").every((c) => c.options.secure)).toBe(true);
    expect(sessionCookies(tokens, "development").some((c) => c.options.secure)).toBe(false);
  });

  it("carries the backend expiry rather than a client guess", () => {
    const access = sessionCookies(tokens, "production").find((c) => c.name === ACCESS_COOKIE);
    const refresh = sessionCookies(tokens, "production").find((c) => c.name === REFRESH_COOKIE);
    expect(access?.options.expires.toISOString()).toBe("2026-12-24T00:15:00.000Z");
    expect(refresh?.options.expires.toISOString()).toBe("2027-01-23T00:00:00.000Z");
    expect(access?.value).toBe("at-value");
    expect(refresh?.value).toBe("rt-value");
  });

  it("falls back to a short life when the API sends an unparsable date", () => {
    const [access] = sessionCookies({ ...tokens, accessExpiresAt: "not-a-date" }, "production");
    expect(access?.options.expires.getTime()).toBeGreaterThan(Date.now());
  });

  it("clears both cookies with the same flags", () => {
    const cleared = clearedCookies("production");
    expect(cleared.map((c) => c.name)).toEqual([ACCESS_COOKIE, REFRESH_COOKIE]);
    expect(cleared.every((c) => c.value === "" && c.options.expires.getTime() === 0)).toBe(true);
    expect(cleared.every((c) => c.options.httpOnly && c.options.secure)).toBe(true);
  });
});
