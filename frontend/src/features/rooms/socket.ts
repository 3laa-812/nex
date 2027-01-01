import { parseFrame, retryDelay, subscribeFrame, type Frame } from "./protocol";

export type ConnectionStatus = "connecting" | "live" | "reconnecting" | "closed";

/** A new one-time ticket, or why there is none. `final` means stop trying. */
export type Ticket = { ok: true; ticket: string } | { ok: false; final: boolean };

type Options = {
  url: string;
  roomId: string;
  getTicket: () => Promise<Ticket>;
  /** The newest message already held, so the server replays only the gap. */
  lastSeq: () => number;
  onFrame: (frame: Frame) => void;
  onStatus: (status: ConnectionStatus) => void;
  makeSocket?: (url: string) => WebSocket;
};

/**
 * One room connection that survives drops: every attempt needs a fresh ticket,
 * waits longer after each failure, and asks for what it missed.
 */
export function openRoomSocket({
  url,
  roomId,
  getTicket,
  lastSeq,
  onFrame,
  onStatus,
  makeSocket = (target) => new WebSocket(target),
}: Options) {
  let socket: WebSocket | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let attempt = 0;
  let stopped = false;
  let serverDelay: number | null = null;

  function retry() {
    if (stopped) return;
    onStatus("reconnecting");
    timer = setTimeout(connect, serverDelay ?? retryDelay(attempt++));
    serverDelay = null;
  }

  async function connect() {
    const result = await getTicket();
    if (stopped) return;
    if (!result.ok) {
      if (result.final) onStatus("closed");
      else retry();
      return;
    }
    const next = makeSocket(`${url}?ticket=${encodeURIComponent(result.ticket)}`);
    socket = next;
    next.onopen = () => {
      attempt = 0;
      next.send(subscribeFrame(roomId, lastSeq()));
      onStatus("live");
    };
    next.onmessage = (event) => {
      const frame = parseFrame(event.data);
      if (!frame) return;
      if (frame.t === "reconnect") serverDelay = frame.delayMs;
      onFrame(frame);
    };
    next.onclose = () => {
      if (socket === next) retry();
    };
  }

  onStatus("connecting");
  void connect();

  return {
    /** False when nothing was sent, so the caller keeps the text. */
    send(frame: string): boolean {
      if (socket?.readyState !== 1) return false;
      socket.send(frame);
      return true;
    },
    close() {
      stopped = true;
      clearTimeout(timer);
      socket?.close();
    },
  };
}
