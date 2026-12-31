import "server-only";
import { getSessionResponse } from "@/shared/auth/server";
import { env } from "@/shared/config/env";

const TIMEOUT_MS = 8_000;

/**
 * The outcome of a server-side read. Screens must tell these apart: an outage
 * is never shown as "you have nothing yet".
 */
export type Read<T> = { kind: "ok"; value: T } | { kind: "missing" | "forbidden" | "error" };

async function toRead<T>(response: Promise<Response | null>): Promise<Read<T>> {
  try {
    const res = await response;
    if (res?.status === 403) return { kind: "forbidden" };
    if (res?.status === 404) return { kind: "missing" };
    if (!res?.ok) return { kind: "error" };
    return { kind: "ok", value: (await res.json()) as T };
  } catch {
    return { kind: "error" };
  }
}

/** Read as the signed-in user. */
export const readSession = <T>(path: string) => toRead<T>(getSessionResponse(path));

/** Read a published, anonymous resource (catalogue, public profile). */
export const readPublic = <T>(path: string) =>
  toRead<T>(
    fetch(new URL(path, env.NEX_API_URL), {
      cache: "no-store",
      signal: AbortSignal.timeout(TIMEOUT_MS),
    }),
  );
