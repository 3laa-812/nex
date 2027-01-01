import { describe, expect, it } from "vitest";
import type { RoomMessage } from "@/shared/api/rooms";
import {
  chatFrame,
  fitsFrame,
  formatClock,
  mergeMessages,
  parseFrame,
  remainingSeconds,
  retryDelay,
  type Timer,
} from "./protocol";

const message = (seq: number): RoomMessage => ({
  id: `m${seq}`,
  roomId: "r",
  seq,
  authorId: "u",
  kind: "chat",
  body: "hi",
  clientId: `c${seq}`,
  createdAt: "2027-01-01T10:00:00Z",
});

describe("parseFrame", () => {
  it("reads the frames the gateway sends", () => {
    expect(parseFrame(JSON.stringify({ t: "event", d: message(1) }))).toMatchObject({ t: "event" });
    expect(parseFrame('{"t":"presence","d":{"joined":[],"left":[]}}')).toEqual({ t: "presence" });
    expect(parseFrame('{"t":"reconnect","d":{"delayMs":700}}')).toEqual({ t: "reconnect", delayMs: 700 });
  });

  it("ignores anything unexpected", () => {
    for (const raw of ["not json", "null", '{"t":"event","d":{}}', '{"t":"timer","d":{"state":"x"}}', 5]) {
      expect(parseFrame(raw)).toBeNull();
    }
  });
});

describe("mergeMessages", () => {
  it("drops replayed copies and keeps server order", () => {
    const merged = mergeMessages([message(2), message(3)], [message(1), message(3)]);
    expect(merged.map((m) => m.seq)).toEqual([1, 2, 3]);
  });
});

describe("timer", () => {
  const timer: Timer = { sessionId: "s", state: "running", startedAt: "2027-01-01T10:00:00Z", durationSec: 1500 };
  const start = Date.parse(timer.startedAt!);

  it("follows the server clock, not the device clock", () => {
    // The device is an hour behind.
    expect(remainingSeconds(timer, 3_600_000, start + 60_000 - 3_600_000)).toBe(1440);
  });

  it("is zero once over or not running", () => {
    expect(remainingSeconds(timer, 0, start + 2_000_000)).toBe(0);
    expect(remainingSeconds({ ...timer, state: "ended" }, 0, start)).toBe(0);
  });

  it("formats minutes and hours", () => {
    expect([formatClock(65), formatClock(3725)]).toEqual(["01:05", "1:02:05"]);
  });
});

describe("limits", () => {
  it("counts bytes, so long Arabic text is refused before the server drops us", () => {
    const id = "3f2504e0-4f89-11d3-9a0c-0305e82c3301";
    expect(fitsFrame(chatFrame(id, "a".repeat(2000), id))).toBe(true);
    expect(fitsFrame(chatFrame(id, "م".repeat(2000), id))).toBe(false);
  });

  it("backs off up to half a minute", () => {
    expect([retryDelay(0), retryDelay(3), retryDelay(20)]).toEqual([1000, 8000, 30000]);
  });
});
