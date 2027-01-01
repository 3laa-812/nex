import { describe, expect, it } from "vitest";
import { accountChanges, type AccountDraft } from "./model";

const saved: AccountDraft = { displayName: "Alaa", handle: "", timezone: "Africa/Cairo", locale: "ar" };

describe("accountChanges", () => {
  it("sends nothing when nothing changed", () => {
    expect(accountChanges(saved, { ...saved, displayName: " Alaa " })).toBeNull();
  });

  it("sends only the changed fields, with the handle lowercased", () => {
    expect(accountChanges(saved, { ...saved, handle: "Alaa-R", locale: "en" })).toEqual({
      handle: "alaa-r",
      locale: "en",
    });
  });

  it("never clears a name or handle with an empty box", () => {
    expect(accountChanges({ ...saved, handle: "alaa" }, { ...saved, displayName: "", handle: "" })).toBeNull();
  });
});
