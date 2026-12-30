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
    expect(keys(["student"])).toEqual([
      "home",
      "missions",
      "learn",
      "simulations",
      "careerFit",
      "evidence",
      "mentors",
      "settings",
    ]);
  });
  it("adds the areas the route guards allow", () => {
    expect(keys(["student", "mentor"])).toEqual([
      "home",
      "missions",
      "learn",
      "simulations",
      "careerFit",
      "evidence",
      "mentors",
      "mentoring",
      "settings",
    ]);
    // An admin may enter the reviewer area too, because the guard says so.
    expect(keys(["admin"])).toEqual([
      "home",
      "missions",
      "learn",
      "simulations",
      "careerFit",
      "evidence",
      "mentors",
      "reviewer",
      "mentoring",
      "admin",
      "settings",
    ]);
  });
  it("gives the reviewer role its queue and nothing else extra", () => {
    expect(keys(["reviewer"])).toEqual([
      "home",
      "missions",
      "learn",
      "simulations",
      "careerFit",
      "evidence",
      "mentors",
      "reviewer",
      "settings",
    ]);
  });
  it("keeps the reviewer queue away from a student", () => {
    expect(keys(["student"])).not.toContain("reviewer");
    expect(keys(["mentor"])).not.toContain("reviewer");
  });
  it("grants nothing for an unknown role and has no reviewer page yet", () => {
    expect(keys(["reviewer", "root"])).toEqual([
      "home",
      "missions",
      "learn",
      "simulations",
      "careerFit",
      "evidence",
      "mentors",
      "reviewer",
      "settings",
    ]);
  });
});

describe("dockDestinations", () => {
  it("keeps a student's dock at four, led by the practice pages", () => {
    expect(dock(["student"])).toEqual(["home", "missions", "learn", "simulations"]);
  });
  it("keeps a role holder's dock at four as well", () => {
    expect(dock(["student", "mentor"])).toEqual(["home", "missions", "learn", "simulations"]);
    expect(dock(["admin"])).toEqual(["home", "missions", "learn", "simulations"]);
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
    expect(currentHref("/evidence", items)).toBe("/evidence");
    expect(currentHref("/missions/abc", items)).toBe("/missions");
    expect(currentHref("/reviewer/assignments/abc", destinationsFor(["reviewer"]).areas)).toBe(
      "/reviewer/queue",
    );
    expect(currentHref("/submissions/abc", items)).toBe("");
  });
  it("matches whole segments only", () => {
    expect(currentHref("/homepage", items)).toBe("");
    expect(currentHref("/learned", items)).toBe("");
  });
});
