import "server-only";
import { getSessionResponse } from "@/shared/auth/server";
import type { components } from "@/shared/api/schema";

type Schema = components["schemas"];
export type Read<T> = { kind: "ok"; value: T } | { kind: "missing" | "error" | "forbidden" };

async function read<T>(response: Promise<Response | null>): Promise<Read<T>> {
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

export const QUEUE_STATES = ["assigned", "completed", "expired", "declined"] as const;
export type QueueState = (typeof QUEUE_STATES)[number];

export const queueStateFrom = (value: string | string[] | undefined): QueueState =>
  typeof value === "string" && (QUEUE_STATES as readonly string[]).includes(value)
    ? (value as QueueState)
    : "assigned";

export const getQueue = (state: QueueState) =>
  read<Schema["ReviewerQueuePage"]>(
    getSessionResponse(`/v1/reviewer/queue?${new URLSearchParams({ state })}`),
  );

export const getAssignment = (id: string) =>
  read<Schema["ReviewerAssignmentDetail"]>(
    getSessionResponse(`/v1/reviewer/assignments/${id}`),
  );
