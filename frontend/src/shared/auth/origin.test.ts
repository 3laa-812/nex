import { describe, expect, it } from "vitest";
import { isSameOrigin } from "./origin";

describe("isSameOrigin", () => {
  it("allows the app's own origin", () => {
    expect(isSameOrigin("https://nex.example", "nex.example")).toBe(true);
  });

  it("rejects another host, including a lookalike subdomain", () => {
    expect(isSameOrigin("https://evil.example", "nex.example")).toBe(false);
    expect(isSameOrigin("https://nex.example.evil.example", "nex.example")).toBe(false);
  });

  it("rejects a request the browser marks cross-site even without an Origin header", () => {
    expect(isSameOrigin(null, "nex.example", "cross-site")).toBe(false);
  });

  it("allows a same-origin server call that carries no Origin", () => {
    expect(isSameOrigin(null, "nex.example", "same-origin")).toBe(true);
  });

  it("rejects an unparsable Origin", () => {
    expect(isSameOrigin("not a url", "nex.example")).toBe(false);
  });
});
