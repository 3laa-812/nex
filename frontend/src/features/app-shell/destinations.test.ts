import { describe, expect, it } from "vitest";
import { currentHref, destinationsFor, dockDestinations } from "./destinations";

const all = (roles: string[]) => {
  const { main, practice, areas, account } = destinationsFor(roles);
  return [...main, ...practice, ...areas, ...account];
};
const keys = (roles: string[]) => all(roles).map((d) => d.key);
const dock = (roles: string[]) => dockDestinations(destinationsFor(roles)).map((d) => d.key);

describe("destinationsFor", () => {
  it("gives a student the practice pages before the account page", () => {
    expect(keys(["student"])).toEqual(["home", "learn", "simulations", "careerFit", "settings"]);
  });
  it("adds the areas the route guards allow", () => {
    expect(keys(["student", "mentor"])).toEqual([
      "home",
      "learn",
      "simulations",
      "careerFit",
      "mentoring",
      "settings",
    ]);
    expect(keys(["admin"])).toEqual([
      "home",
      "learn",
      "simulations",
      "careerFit",
      "mentoring",
      "admin",
      "settings",
    ]);
  });
  it("grants nothing for an unknown role and has no reviewer page yet", () => {
    expect(keys(["reviewer", "root"])).toEqual([
      "home",
      "learn",
      "simulations",
      "careerFit",
      "settings",
    ]);
  });
});

describe("dockDestinations", () => {
  it("keeps a student's dock at four, with the account page last", () => {
    expect(dock(["student"])).toEqual(["home", "learn", "simulations", "settings"]);
  });
  it("gives a role area the slot the account page would take", () => {
    expect(dock(["student", "mentor"])).toEqual(["home", "learn", "simulations", "mentoring"]);
    expect(dock(["admin"])).toEqual(["home", "learn", "simulations", "mentoring"]);
  });
  it("never offers more than the tab bar holds", () => {
    for (const roles of [["student"], ["student", "mentor"], ["admin"], ["reviewer", "root"]]) {
      expect(dock(roles).length).toBeLessThanOrEqual(4);
    }
  });
});

describe("currentHref", () => {
  const { main, practice, account } = destinationsFor([]);
  const items = [...main, ...practice, ...account];

  it("keeps a section current on its child pages", () => {
    expect(currentHref("/settings/account", items)).toBe("/settings/profile");
    expect(currentHref("/home", items)).toBe("/home");
    expect(currentHref("/learn/abc/topics/def", items)).toBe("/learn");
    expect(currentHref("/simulations/runs/abc/result", items)).toBe("/simulations");
    expect(currentHref("/career-fit", items)).toBe("/career-fit");
  });
  it("matches whole segments only", () => {
    expect(currentHref("/homepage", items)).toBe("");
    expect(currentHref("/learned", items)).toBe("");
  });
});
