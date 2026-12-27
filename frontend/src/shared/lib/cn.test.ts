import { describe, expect, it } from "vitest";
import { cn } from "./cn";

describe("cn", () => {
  it("merges conflicting tailwind classes", () => {
    expect(cn("px-2", "px-4")).toBe("px-4");
  });
});

describe("cn with the NEX scale", () => {
  it("lets a later size, radius or shadow win", () => {
    expect(cn("text-md text-lg")).toBe("text-lg");
    expect(cn("rounded-pill rounded-md")).toBe("rounded-md");
    expect(cn("shadow-press shadow-md")).toBe("shadow-md");
  });

  it("keeps a size next to a color", () => {
    expect(cn("text-md text-muted")).toBe("text-md text-muted");
  });
});
