import { describe, expect, it } from "vitest";
import {
  forbiddenPath,
  hasAnyRole,
  landingPath,
  localeLessPath,
  safeReturnTo,
  signInPath,
} from "./roles";

describe("hasAnyRole", () => {
  it("matches a held role", () => {
    expect(hasAnyRole(["student", "mentor"], ["mentor"])).toBe(true);
  });
  it("grants nothing for an empty requirement", () => {
    expect(hasAnyRole(["admin"], [])).toBe(false);
  });
  it("ignores roles the frontend does not know", () => {
    expect(hasAnyRole(["wizard"], ["admin"])).toBe(false);
  });
  it("handles a missing roles array", () => {
    expect(hasAnyRole(undefined, ["student"])).toBe(false);
  });
});

describe("landingPath", () => {
  it("sends a new account to onboarding", () => {
    expect(landingPath("ar", ["student"], false)).toBe("/ar/onboarding");
  });
  it("sends a student home", () => {
    expect(landingPath("en", ["student"], true)).toBe("/en/home");
  });
  it("prefers admin over mentor", () => {
    expect(landingPath("ar", ["mentor", "admin"], true)).toBe("/ar/admin");
  });
  it("sends a mentor to the mentor workspace", () => {
    expect(landingPath("ar", ["mentor"], true)).toBe("/ar/mentor");
  });
});

describe("safeReturnTo", () => {
  it("keeps a path inside the locale", () => {
    expect(safeReturnTo("/ar/home", "ar")).toBe("/ar/home");
  });
  it("drops another locale", () => {
    expect(safeReturnTo("/en/home", "ar")).toBeNull();
  });
  it("drops an absolute URL", () => {
    expect(safeReturnTo("https://evil.example/ar", "ar")).toBeNull();
  });
  it("drops a protocol-relative path", () => {
    expect(safeReturnTo("//evil.example", "ar")).toBeNull();
  });
  it("drops a backslash escape", () => {
    expect(safeReturnTo("/ar\\..\\en", "ar")).toBeNull();
  });
  it("drops control characters", () => {
    expect(safeReturnTo("/ar/ho\nme", "ar")).toBeNull();
  });
});

describe("paths", () => {
  it("carries a safe returnTo into sign-in", () => {
    expect(signInPath("ar", "/ar/settings/profile")).toBe(
      "/ar/sign-in?returnTo=%2Far%2Fsettings%2Fprofile",
    );
  });
  it("drops an unsafe returnTo", () => {
    expect(signInPath("ar", "https://evil.example")).toBe("/ar/sign-in");
  });
  it("names the forbidden page", () => {
    expect(forbiddenPath("en")).toBe("/en/forbidden");
  });
  it("strips the locale for the locale-aware router", () => {
    expect(localeLessPath("/ar/home", "ar")).toBe("/home");
    expect(localeLessPath("/ar", "ar")).toBe("/");
    expect(localeLessPath("/home", "ar")).toBe("/home");
  });
});
