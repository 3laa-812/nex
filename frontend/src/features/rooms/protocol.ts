import type { RoomMessage } from "@/shared/api/rooms";

/** The server refuses larger frames and drops the connection. */
export const MAX_FRAME_BYTES = 4096;
/** Older messages are dropped from memory; history stays on the server. */
export const MAX_KEPT = 300;

export type Timer = {
  sessionId: string;
  state: "scheduled" | "running" | "ended" | "cancelled";
  startedAt: string | null;
  durationSec: number;
};

export type Frame =
  | { t: "event"; message: RoomMessage }
  | { t: "timer"; timer: Timer; serverNow: string }
  | { t: "presence" }
  | { t: "error"; code: string }
  | { t: "reconnect"; delayMs: number }
  | { t: "resync" };

type Bag = Record<string, unknown>;
const bag = (value: unknown): Bag => (typeof value === "object" && value !== null ? (value as Bag) : {});
const STATES = ["scheduled", "running", "ended", "cancelled"] as const;

/** Reads one server frame. Anything unexpected is ignored, never thrown. */
export function parseFrame(raw: unknown): Frame | null {
  if (typeof raw !== "string") return null;
  let envelope: Bag;
  try {
    envelope = bag(JSON.parse(raw));
  } catch {
    return null;
  }
  const d = bag(envelope.d);
  switch (envelope.t) {
    case "event":
      return typeof d.id === "string" && typeof d.seq === "number" && typeof d.body === "string"
        ? { t: "event", message: d as unknown as RoomMessage }
        : null;
    case "timer": {
      const state = STATES.find((item) => item === d.state);
      if (!state || typeof d.sessionId !== "string" || typeof d.durationSec !== "number") return null;
      return {
        t: "timer",
        serverNow: String(d.serverNow),
        timer: {
          sessionId: d.sessionId,
          state,
          startedAt: typeof d.startedAt === "string" ? d.startedAt : null,
          durationSec: d.durationSec,
        },
      };
    }
    case "presence":
      return { t: "presence" };
    case "error":
      return { t: "error", code: String(d.code) };
    case "reconnect":
      return { t: "reconnect", delayMs: typeof d.delayMs === "number" ? d.delayMs : 1000 };
    case "resync":
      return { t: "resync" };
    default:
      return null;
  }
}

/** One copy of each message, in server order. */
export function mergeMessages(current: readonly RoomMessage[], incoming: readonly RoomMessage[]) {
  const byId = new Map(current.map((message) => [message.id, message]));
  for (const message of incoming) byId.set(message.id, message);
  return [...byId.values()].sort((a, b) => a.seq - b.seq).slice(-MAX_KEPT);
}

const channel = (roomId: string) => `room:${roomId}`;

export const subscribeFrame = (roomId: string, lastSeq: number) =>
  JSON.stringify({ t: "sub", ch: channel(roomId), d: { lastSeq } });

export const chatFrame = (roomId: string, body: string, clientId: string) =>
  JSON.stringify({ t: "msg", ch: channel(roomId), d: { kind: "chat", body, clientId } });

/** Arabic takes two bytes a letter, so a character limit alone is not enough. */
export const fitsFrame = (frame: string) => new TextEncoder().encode(frame).length <= MAX_FRAME_BYTES;

export const retryDelay = (attempt: number) => Math.min(30_000, 1_000 * 2 ** attempt);

/**
 * Seconds left on the server's clock. `offsetMs` is server time minus this
 * device's time, so a wrong device clock does not move the timer.
 */
export function remainingSeconds(timer: Timer, offsetMs: number, nowMs: number): number {
  if (timer.state !== "running" || !timer.startedAt) return 0;
  const end = Date.parse(timer.startedAt) + timer.durationSec * 1000;
  return Math.max(0, Math.ceil((end - (nowMs + offsetMs)) / 1000));
}

export function formatClock(seconds: number): string {
  const two = (n: number) => String(n).padStart(2, "0");
  const h = Math.floor(seconds / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  return `${h ? `${h}:` : ""}${two(m)}:${two(seconds % 60)}`;
}
