// @vitest-environment node
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("server-only", () => ({}));

const jwt = (exp: number) => `h.${Buffer.from(JSON.stringify({ exp })).toString("base64url")}.s`;
const pair = { accessToken: "a2", refreshToken: "r2", user: {} };
const ok = () => new Response(JSON.stringify(pair), { status: 200 });
const denied = () => new Response("{}", { status: 401 });

let session: typeof import("./session");
const fetchMock = vi.fn<typeof fetch>();

beforeEach(async () => {
  vi.resetModules();
  vi.stubGlobal("fetch", fetchMock);
  fetchMock.mockReset();
  session = await import("./session");
});
afterEach(() => vi.unstubAllGlobals());

describe("needsRefresh", () => {
  const now = 1_000_000_000_000;
  it("rotates a missing, expired or nearly expired token", () => {
    expect(session.needsRefresh(undefined, now)).toBe(true);
    expect(session.needsRefresh(jwt(now / 1000 - 1), now)).toBe(true);
    expect(session.needsRefresh(jwt(now / 1000 + 30), now)).toBe(true);
  });
  it("leaves a fresh or unreadable token alone", () => {
    expect(session.needsRefresh(jwt(now / 1000 + 600), now)).toBe(false);
    expect(session.needsRefresh("opaque", now)).toBe(false);
  });
});

describe("refreshSession", () => {
  it("spends a refresh token once for callers that overlap or follow closely", async () => {
    fetchMock.mockImplementation(async () => ok());
    const [a, b] = await Promise.all([session.refreshSession("r1"), session.refreshSession("r1")]);
    const c = await session.refreshSession("r1");
    expect([a, b, c]).toEqual([pair, pair, pair]);
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });
  it("asks again when another instance won the rotation", async () => {
    fetchMock.mockResolvedValueOnce(denied()).mockResolvedValueOnce(ok());
    expect(await session.refreshSession("r1")).toEqual(pair);
  });
  it("gives up on a rejected token and does not remember the failure", async () => {
    fetchMock.mockImplementation(async () => denied());
    expect(await session.refreshSession("r1")).toBeNull();
    fetchMock.mockImplementation(async () => ok());
    expect(await session.refreshSession("r1")).toEqual(pair);
  });
  it("returns null when the API is unreachable", async () => {
    fetchMock.mockRejectedValue(new Error("down"));
    expect(await session.refreshSession("r1")).toBeNull();
  });
});
