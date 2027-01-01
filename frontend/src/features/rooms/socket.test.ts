import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { openRoomSocket, type ConnectionStatus, type Ticket } from "./socket";

class FakeSocket {
  readyState = 0;
  sent: string[] = [];
  onopen: (() => void) | null = null;
  onmessage: ((event: { data: string }) => void) | null = null;
  onclose: (() => void) | null = null;
  constructor(readonly url: string) {}
  send(frame: string) {
    this.sent.push(frame);
  }
  open() {
    this.readyState = 1;
    this.onopen?.();
  }
  close() {
    this.readyState = 3;
    this.onclose?.();
  }
}

describe("openRoomSocket", () => {
  beforeEach(() => void vi.useFakeTimers());
  afterEach(() => void vi.useRealTimers());

  const setup = (tickets: Ticket[]) => {
    const sockets: FakeSocket[] = [];
    const statuses: ConnectionStatus[] = [];
    let seq = 4;
    const room = openRoomSocket({
      url: "ws://x/v1",
      roomId: "r",
      getTicket: async () => tickets.shift() ?? { ok: true, ticket: "again" },
      lastSeq: () => seq,
      onFrame: () => {},
      onStatus: (status) => statuses.push(status),
      makeSocket: (url) => {
        const socket = new FakeSocket(url);
        sockets.push(socket);
        return socket as unknown as WebSocket;
      },
    });
    return { room, sockets, statuses, advanceSeq: (next: number) => (seq = next) };
  };

  it("reconnects with a new ticket and asks for what it missed", async () => {
    const { sockets, statuses, advanceSeq } = setup([{ ok: true, ticket: "one" }]);
    await vi.advanceTimersByTimeAsync(0);
    sockets[0].open();
    advanceSeq(9);
    sockets[0].close();
    await vi.advanceTimersByTimeAsync(1000);
    sockets[1].open();

    expect(sockets.map((s) => s.url)).toEqual(["ws://x/v1?ticket=one", "ws://x/v1?ticket=again"]);
    expect(JSON.parse(sockets[1].sent[0]).d).toEqual({ lastSeq: 9 });
    expect(statuses).toEqual(["connecting", "live", "reconnecting", "live"]);
  });

  it("stops when the room will not take us back", async () => {
    const { sockets, statuses } = setup([{ ok: false, final: true }]);
    await vi.advanceTimersByTimeAsync(60_000);
    expect(sockets).toHaveLength(0);
    expect(statuses).toEqual(["connecting", "closed"]);
  });

  it("does not reconnect after the screen closes it, and reports unsent text", async () => {
    const { room, sockets } = setup([]);
    await vi.advanceTimersByTimeAsync(0);
    expect(room.send("x")).toBe(false);
    sockets[0].open();
    expect(room.send("x")).toBe(true);
    room.close();
    await vi.advanceTimersByTimeAsync(60_000);
    expect(sockets).toHaveLength(1);
  });
});
