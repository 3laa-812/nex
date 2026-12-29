import { describe, expect, it } from "vitest";
import { currentHref, destinationsFor } from "./destinations";

const keys = (roles: string[]) => {
  const { main, areas, account } = destinationsFor(roles);
  return [...main, ...areas, ...account].map((d) => d.key);
};

describe("destinationsFor", () => {
  it("shows a student only home and settings", () => {
    expect(keys(["student"])).toEqual(["home", "settings"]);
  });
  it("adds the areas the route guards allow", () => {
    expect(keys(["student", "mentor"])).toEqual(["home", "mentoring", "settings"]);
    expect(keys(["admin"])).toEqual(["home", "mentoring", "admin", "settings"]);
  });
  it("grants nothing for an unknown role and has no reviewer page yet", () => {
    expect(keys(["reviewer", "root"])).toEqual(["home", "settings"]);
  });
  it("never offers more than the tab bar holds", () => {
    expect(keys(["student", "mentor", "reviewer", "employer", "admin"]).length).toBeLessThanOrEqual(4);
  });
});

describe("currentHref", () => {
  const { account, main } = destinationsFor([]);
  const items = [...main, ...account];

  it("keeps a section current on its child pages", () => {
    expect(currentHref("/settings/account", items)).toBe("/settings/profile");
    expect(currentHref("/home", items)).toBe("/home");
  });
  it("matches whole segments only", () => {
    expect(currentHref("/homepage", items)).toBe("");
  });
});
