import type { TimerState } from "./timer-panel";

// Per-device conveniences only: the API has neither "my rooms" nor "what is
// running now". Storage can be unavailable, and everything works without it.
const RECENT = "nex.rooms.recent";
const timerKey = (roomId: string) => `nex.rooms.timer.${roomId}`;

export type RecentRoom = { id: string; title: string };

export function readRecent(raw: string | null): RecentRoom[] {
  try {
    const list: unknown = JSON.parse(raw ?? "[]");
    if (!Array.isArray(list)) return [];
    return list.filter(
      (item): item is RecentRoom =>
        typeof item?.id === "string" && /^[0-9a-f-]{36}$/i.test(item.id) && typeof item.title === "string",
    );
  } catch {
    return [];
  }
}

export function recentRaw(): string | null {
  try {
    return window.localStorage.getItem(RECENT);
  } catch {
    return null;
  }
}

export function rememberRoom(room: RecentRoom) {
  try {
    const others = readRecent(recentRaw()).filter((item) => item.id !== room.id);
    window.localStorage.setItem(RECENT, JSON.stringify([room, ...others].slice(0, 5)));
  } catch {}
}

export function forgetRoom(id: string) {
  try {
    const others = readRecent(recentRaw()).filter((item) => item.id !== id);
    window.localStorage.setItem(RECENT, JSON.stringify(others));
  } catch {}
}

export function rememberTimer(roomId: string, value: TimerState) {
  try {
    window.sessionStorage.setItem(timerKey(roomId), JSON.stringify(value));
  } catch {}
}

/** A stored timer counts only while it is still running. */
export function recallTimer(roomId: string): TimerState | null {
  try {
    const value = JSON.parse(window.sessionStorage.getItem(timerKey(roomId)) ?? "null") as TimerState | null;
    const { state, startedAt, durationSec } = value?.timer ?? {};
    if (state !== "running" || !startedAt || !durationSec) return null;
    return Date.parse(startedAt) + durationSec * 1000 > Date.now() + value!.offsetMs ? value : null;
  } catch {
    return null;
  }
}
