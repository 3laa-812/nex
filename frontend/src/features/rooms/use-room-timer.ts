"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { currentSession } from "@/shared/api/rooms";
import type { MyGoal, TimerState } from "./timer-panel";

/**
 * The timer the room shows. Socket frames keep it current; a read on arrival
 * and after every reconnect covers what happened while nobody was listening.
 */
export function useRoomTimer(roomId: string, meId: string) {
  const [timer, setTimer] = useState<TimerState | null>(null);
  const [myGoal, setMyGoal] = useState<MyGoal | null>(null);
  /** Counts updates, so a slow read never overwrites something newer. */
  const version = useRef(0);

  const changeTimer = useCallback((next: TimerState) => {
    version.current += 1;
    setTimer(next);
  }, []);

  const syncTimer = useCallback(async () => {
    const before = version.current;
    const result = await currentSession(roomId);
    if (!result.ok || version.current !== before) return;
    const { session, serverNow, goals } = result.value;
    if (session?.state !== "running") {
      // Nothing is running any more, so a countdown still showing is over.
      setTimer((current) =>
        current?.timer.state === "running" ? { ...current, timer: { ...current.timer, state: "ended" } } : current,
      );
      return;
    }
    const mine = goals.find((goal) => goal.userId === meId);
    setMyGoal(mine ? { sessionId: session.id, goal: mine.goal, achieved: mine.achieved ?? null } : null);
    setTimer({
      timer: {
        sessionId: session.id,
        state: session.state,
        startedAt: session.startedAt ?? null,
        durationSec: session.durationMin * 60,
      },
      offsetMs: Date.parse(serverNow) - Date.now() || 0,
    });
  }, [roomId, meId]);

  useEffect(() => {
    void Promise.resolve().then(syncTimer);
  }, [syncTimer]);

  return { timer, myGoal, changeTimer, syncTimer };
}
