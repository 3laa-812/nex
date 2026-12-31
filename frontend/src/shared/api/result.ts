/** Why a write did not happen, in terms a screen can act on. */
export type WriteFailure =
  | "offline"
  | "conflict"
  | "forbidden"
  | "invalid"
  | "tooLarge"
  | "limited"
  | "failed";

export type WriteResult<T> =
  | { ok: true; value: T }
  | {
      ok: false;
      reason: WriteFailure;
      /** The problem `code` from the backend, when it sent one. */
      code?: string;
      /** True when the server may or may not have applied the write. */
      unknown: boolean;
    };

const REASONS: Record<number, WriteFailure> = {
  400: "invalid",
  403: "forbidden",
  409: "conflict",
  412: "conflict",
  413: "tooLarge",
  422: "invalid",
  429: "limited",
};

type Call<T> = Promise<{ data?: T; error?: unknown; response: Response }>;

/**
 * Turns an openapi-fetch call into a result and never throws. A network error
 * or a 5xx leaves the outcome unknown, so the caller must retry with the same
 * idempotency key. Any other answer is final.
 */
export async function send<T>(call: () => Call<T>): Promise<WriteResult<T>> {
  try {
    const { data, error, response } = await call();
    if (response.ok) return { ok: true, value: data as T };
    const code = (error as { code?: unknown } | undefined)?.code;
    return {
      ok: false,
      reason: REASONS[response.status] ?? "failed",
      code: typeof code === "string" ? code : undefined,
      unknown: response.status >= 500,
    };
  } catch {
    return { ok: false, reason: "offline", unknown: true };
  }
}
