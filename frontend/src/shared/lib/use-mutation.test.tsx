import { act, renderHook } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { send, type WriteResult } from "@/shared/api/result";
import { useMutation } from "./use-mutation";

const offline: WriteResult<null> = { ok: false, reason: "offline", unknown: true };

describe("useMutation", () => {
  const setup = (answers: WriteResult<null>[]) => {
    const keys: string[] = [];
    const hook = renderHook(() =>
      useMutation(async (_input: string, key: string) => {
        keys.push(key);
        return answers.shift() ?? { ok: true as const, value: null };
      }),
    );
    const run = (input: string) => act(async () => void (await hook.result.current.run(input)));
    return { keys, run, hook };
  };

  it("keeps the key while the outcome is unknown, so a retry cannot duplicate", async () => {
    const { keys, run, hook } = setup([offline]);
    await run("a");
    expect(hook.result.current.failure).toBe("offline");
    await run("a");
    expect(keys[1]).toBe(keys[0]);
    expect(hook.result.current.done).toBe(true);
  });

  it("starts a new key after a final answer or a changed input", async () => {
    const { keys, run } = setup([{ ok: false, reason: "conflict", unknown: false }, offline]);
    await run("a");
    await run("a");
    await run("b");
    expect(new Set(keys).size).toBe(3);
  });
});

describe("send", () => {
  it("turns a network error into a retryable failure instead of throwing", async () => {
    await expect(send(() => Promise.reject(new TypeError("down")))).resolves.toEqual({
      ok: false,
      reason: "offline",
      unknown: true,
    });
  });
});
