import { describe, expect, it } from "vitest";
import { currentHref, destinationsFor, dockDestinations } from "./destinations";

const all = (roles: string[]) => {
  const { main, practice, areas, account } = destinationsFor(roles);
  return [...main, ...practice, ...areas, ...account];
};
const keys = (roles: string[]) => all(roles).map((d) => d.key);
const dock = (roles: string[]) => dockDestinations(destinationsFor(roles)).dock.map((d) => d.key);

describe("destinationsFor", () => {
  it("gives a student the practice pages before the account page", () => {
    expect(keys(["student"])).toEqual([
      "home",
      "missions",
      "learn",
      "rooms",
      "simulations",
      "careerFit",
      "evidence",
      "mentors",
      "sessions",
      "settings",
    ]);
  });
  it("adds the areas the route guards allow", () => {
    expect(keys(["student", "mentor"])).toEqual([
      "home",
      "missions",
      "learn",
      "rooms",
      "simulations",
      "careerFit",
      "evidence",
      "mentors",
      "sessions",
      "mentoring",
      "settings",
    ]);
    // An admin may enter the reviewer area too, because the guard says so.
    expect(keys(["admin"])).toEqual([
      "home",
      "missions",
      "learn",
      "rooms",
      "simulations",
      "careerFit",
      "evidence",
      "mentors",
      "sessions",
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
      "rooms",
      "simulations",
      "careerFit",
      "evidence",
      "mentors",
      "sessions",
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
      "rooms",
      "simulations",
      "careerFit",
      "evidence",
      "mentors",
      "sessions",
      "reviewer",
      "settings",
    ]);
  });
});

describe("dockDestinations", () => {
  it("holds home, missions, proof and mentors for every role", () => {
    for (const roles of [["student"], ["student", "mentor"], ["admin"]]) {
      expect(dock(roles)).toEqual(["home", "missions", "evidence", "mentors"]);
    }
  });
  it("leaves every other destination in the More menu", () => {
    for (const roles of [["student"], ["student", "mentor"], ["admin"], ["reviewer"]]) {
      const { dock: inDock, more } = dockDestinations(destinationsFor(roles));
      expect([...inDock, ...more].map((d) => d.key).sort()).toEqual(keys(roles).sort());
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
