import { describe, expect, it } from "vitest";
import { hasAnyRole, knownRoles, landingPath, safeReturnTo, signInPath } from "./roles";

describe("roles", () => {
  it("keeps only roles the contract defines", () => {
    expect(knownRoles(["student", "wizard", "admin"])).toEqual(["student", "admin"]);
    expect(knownRoles(undefined)).toEqual([]);
  });

  it("grants nothing when no role is required", () => {
    expect(hasAnyRole(["admin"], [])).toBe(false);
  });

  it("matches on any required role, and an unknown role grants nothing", () => {
    expect(hasAnyRole(["student"], ["mentor", "student"])).toBe(true);
    expect(hasAnyRole(["employer"], ["admin"])).toBe(false);
    expect(hasAnyRole(["wizard"], ["admin"])).toBe(false);
  });

  it("sends a new user to onboarding before any role home", () => {
    expect(landingPath("ar", ["admin"], false)).toBe("/ar/onboarding");
    expect(landingPath("ar", ["admin"], true)).toBe("/ar/admin");
    expect(landingPath("ar", ["mentor"], true)).toBe("/ar/mentor");
    expect(landingPath("ar", ["reviewer"], true)).toBe("/ar/home");
    expect(landingPath("en", ["student"], true)).toBe("/en/home");
  });
});

describe("safeReturnTo", () => {
  it("accepts a path inside the current locale, with or without a query", () => {
    expect(safeReturnTo("/ar/home", "ar")).toBe("/ar/home");
    expect(safeReturnTo("/ar/learn?tab=2", "ar")).toBe("/ar/learn?tab=2");
  });

  it("rejects anything that could leave the site or the locale", () => {
    expect(safeReturnTo("https://evil.example", "ar")).toBeNull();
    expect(safeReturnTo("//evil.example", "ar")).toBeNull();
    expect(safeReturnTo("/\\evil.example", "ar")).toBeNull();
    expect(safeReturnTo("/en/home", "ar")).toBeNull();
    expect(safeReturnTo("/arish", "ar")).toBeNull();
    expect(safeReturnTo("home", "ar")).toBeNull();
    expect(safeReturnTo(null, "ar")).toBeNull();
  });

  it("drops control characters instead of normalising them away", () => {
    expect(safeReturnTo("/ar/ho\nme", "ar")).toBeNull();
  });

  it("builds a sign-in path that carries the destination", () => {
    expect(signInPath("ar", "/ar/learn")).toBe("/ar/sign-in?returnTo=%2Far%2Flearn");
    expect(signInPath("ar", "https://evil.example")).toBe("/ar/sign-in");
  });
});
