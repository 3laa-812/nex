"use client";

import { useCallback, useRef, useState } from "react";
import type { WriteFailure, WriteResult } from "@/shared/api/result";

type Status = "idle" | "pending" | "done" | WriteFailure;

/**
 * One write at a time, with an idempotency key that belongs to the intent.
 *
 * The same input keeps the same key for as long as the outcome is unknown
 * (offline, timeout, 5xx), so a retry cannot create a second record. A new
 * input, or any final answer from the server, starts a new key: the backend
 * replays final answers, so reusing one would repeat the old refusal.
 */
export function useMutation<Input, Output>(
  write: (input: Input, key: string) => Promise<WriteResult<Output>>,
) {
  const [status, setStatus] = useState<Status>("idle");
  const [code, setCode] = useState<string>();
  const intent = useRef<{ fingerprint: string; key: string } | null>(null);
  const busy = useRef(false);

  const run = useCallback(
    async (input: Input): Promise<WriteResult<Output> | null> => {
      // State updates are async; the ref is what stops a double click.
      if (busy.current) return null;
      busy.current = true;
      setStatus("pending");
      setCode(undefined);

      const fingerprint = JSON.stringify(input) ?? "";
      if (intent.current?.fingerprint !== fingerprint) {
        intent.current = { fingerprint, key: crypto.randomUUID() };
      }

      try {
        const result = await write(input, intent.current.key);
        if (result.ok || !result.unknown) intent.current = null;
        setStatus(result.ok ? "done" : result.reason);
        if (!result.ok) setCode(result.code);
        return result;
      } catch {
        setStatus("failed");
        return null;
      } finally {
        busy.current = false;
      }
    },
    [write],
  );

  const pending = status === "pending";
  const failure = status === "idle" || status === "pending" || status === "done" ? null : status;
  return { run, pending, done: status === "done", failure, code };
}
