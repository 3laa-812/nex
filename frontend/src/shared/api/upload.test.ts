import { afterEach, describe, expect, it, vi } from "vitest";

const post = vi.fn();
vi.mock("./client", () => ({ api: { POST: (...args: unknown[]) => post(...args) } }));

import { uploadArtifact, uploadType } from "./upload";

const ok = (data: unknown) => ({ data, response: new Response(null, { status: 200 }) });
const pdf = () => new File(["x"], "report.pdf", { type: "application/pdf" });
const presigned = ok({ uploadId: "u1", url: "https://storage.test/u1", method: "PUT", headers: {} });

afterEach(() => {
  post.mockReset();
  vi.unstubAllGlobals();
});

describe("uploadType", () => {
  it("trusts a known extension and refuses the rest", () => {
    expect(uploadType(new File([], "a.zip", { type: "application/x-zip-compressed" }))).toBe("application/zip");
    expect(uploadType(new File([], "a.exe", { type: "application/x-msdownload" }))).toBeNull();
  });
});

describe("uploadArtifact", () => {
  it("waits until processing makes the upload available", async () => {
    post
      .mockResolvedValueOnce(presigned)
      .mockResolvedValueOnce(ok({ state: "pending" }))
      .mockResolvedValueOnce(ok({ state: "available" }));
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response(null, { status: 200 })));
    await expect(uploadArtifact(pdf(), { pollMs: 0 })).resolves.toEqual({ ok: true, uploadId: "u1" });
  });
  it("reports a rejected file and a failed transfer", async () => {
    post.mockResolvedValueOnce(presigned).mockResolvedValueOnce(ok({ state: "rejected" }));
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response(null, { status: 200 })));
    await expect(uploadArtifact(pdf(), { pollMs: 0 })).resolves.toEqual({ ok: false, reason: "rejected" });

    post.mockResolvedValueOnce(presigned);
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("cors")));
    await expect(uploadArtifact(pdf(), { pollMs: 0 })).resolves.toEqual({ ok: false, reason: "transfer" });
  });
});
