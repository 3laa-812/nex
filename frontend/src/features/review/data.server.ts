import "server-only";
import { readSession } from "@/shared/api/read.server";
import type { components } from "@/shared/api/schema";

type Schema = components["schemas"];

export const QUEUE_STATES = ["assigned", "completed", "expired", "declined"] as const;
export type QueueState = (typeof QUEUE_STATES)[number];

export const queueStateFrom = (value: string | string[] | undefined): QueueState =>
  typeof value === "string" && (QUEUE_STATES as readonly string[]).includes(value)
    ? (value as QueueState)
    : "assigned";

export const getQueue = (state: QueueState) =>
  readSession<Schema["ReviewerQueuePage"]>(`/v1/reviewer/queue?${new URLSearchParams({ state })}`);

export const getAssignment = (id: string) =>
  readSession<Schema["ReviewerAssignmentDetail"]>(`/v1/reviewer/assignments/${id}`);
