"use client";

import { useCallback, useRef, useState, useSyncExternalStore } from "react";
import { useTranslations } from "next-intl";
import { checkIn, endSession, putGoal, scheduleSession, startSession, type RoomSession } from "@/shared/api/rooms";
import { useMutation } from "@/shared/lib/use-mutation";
import { Button, Card, ChoiceGroup, ClockReadout, Input, WriteError } from "@/shared/ui";
import { formatClock, remainingSeconds, type Timer } from "./protocol";

export type TimerState = { timer: Timer; offsetMs: number };
/** What this member already wrote for a session, read back from the server. */
export type MyGoal = { sessionId: string; goal: string; achieved: boolean | null };

const LENGTHS = ["25", "50", "90"] as const;

const everySecond = (onChange: () => void) => {
  const id = setInterval(onChange, 500);
  return () => clearInterval(id);
};
const never = () => () => {};
const wholeSecond = () => Math.floor(Date.now() / 1000) * 1000;

/** The device clock, re-rendering once a second while `active`. */
const useNow = (active: boolean) => useSyncExternalStore(active ? everySecond : never, wholeSecond, () => 0);

const fromSession = (session: RoomSession): TimerState => ({
  timer: {
    sessionId: session.id,
    state: session.state,
    startedAt: session.startedAt ?? null,
    durationSec: session.durationMin * 60,
  },
  offsetMs: 0,
});

export function TimerPanel({
  roomId,
  host,
  value,
  myGoal,
  onChange,
}: {
  roomId: string;
  host: boolean;
  value: TimerState | null;
  myGoal: MyGoal | null;
  onChange: (next: TimerState) => void;
}) {
  const t = useTranslations("rooms");
  const running = value?.timer.state === "running";
  const now = useNow(running);
  const left = value ? remainingSeconds(value.timer, value.offsetMs, now) : 0;
  const live = running && left > 0;

  const [length, setLength] = useState<(typeof LENGTHS)[number]>("25");
  // A scheduled session whose start failed is started again, not duplicated.
  const pendingId = useRef<string | null>(null);
  const start = useMutation(
    useCallback(
      async (minutes: number) => {
        let id = pendingId.current;
        if (!id) {
          const scheduled = await scheduleSession(roomId, new Date().toISOString(), minutes);
          if (!scheduled.ok) return scheduled;
          id = scheduled.value.id;
          pendingId.current = id;
        }
        return startSession(id);
      },
      [roomId],
    ),
  );
  const end = useMutation(useCallback((id: string) => endSession(id), []));

  return (
    <Card>
      <div className="grid justify-items-start gap-4">
        <h2 className="m-0 text-lg font-bold">{t("timerTitle")}</h2>
        {value && running ? (
          <ClockReadout label={t("timeLeft")} value={formatClock(left)} />
        ) : (
          <p className="m-0 text-muted">{t(value ? "timerEnded" : "timerIdle")}</p>
        )}
        <p className="sr-only" role="status">
          {live ? t("timerStarted") : value ? t("timerEnded") : ""}
        </p>
        {host && !live && (
          <>
            <ChoiceGroup
              legend={t("length")}
              value={length}
              onChange={setLength}
              options={LENGTHS.map((minutes) => ({ value: minutes, label: t("minutes", { count: Number(minutes) }) }))}
            />
            <Button
              loading={start.pending}
              onClick={async () => {
                const result = await start.run(Number(length));
                if (!result?.ok) return;
                pendingId.current = null;
                onChange(fromSession(result.value));
              }}
            >
              {t("startTimer")}
            </Button>
            <WriteError failure={start.failure} code={start.code} />
          </>
        )}
        {host && live && value && (
          <>
            <Button
              size="sm"
              variant="secondary"
              loading={end.pending}
              onClick={async () => {
                const result = await end.run(value.timer.sessionId);
                if (result?.ok) onChange(fromSession(result.value));
              }}
            >
              {t("endTimer")}
            </Button>
            <WriteError failure={end.failure} code={end.code} />
          </>
        )}
        {value && (
          <Goal
            key={value.timer.sessionId}
            sessionId={value.timer.sessionId}
            saved={myGoal?.sessionId === value.timer.sessionId ? myGoal : null}
            over={!live}
          />
        )}
      </div>
    </Card>
  );
}

function Goal({ sessionId, saved, over }: { sessionId: string; saved: MyGoal | null; over: boolean }) {
  const t = useTranslations("rooms");
  const [typed, setDraft] = useState<string | null>(null);
  const [written, setGoal] = useState<string | null>(null);
  const [answered, setAnswer] = useState<boolean | null>(null);
  // What was just done here wins over what the server said on arrival.
  const goal = written ?? (saved?.goal || null);
  const answer = answered ?? saved?.achieved ?? null;
  const draft = typed ?? saved?.goal ?? "";
  const save = useMutation(useCallback((text: string) => putGoal(sessionId, text), [sessionId]));
  const report = useMutation(useCallback((achieved: boolean) => checkIn(sessionId, achieved), [sessionId]));

  async function answerWith(achieved: boolean) {
    const result = await report.run(achieved);
    if (result?.ok) setAnswer(achieved);
  }

  if (over && goal === null) return null;
  return (
    <div className="grid justify-items-start gap-3 justify-self-stretch">
      {over ? (
        <>
          <p className="m-0">
            {t("yourGoal")} <bdi>{goal}</bdi>
          </p>
          {answer === null ? (
            <div className="flex flex-wrap gap-3">
              <Button size="sm" loading={report.pending} onClick={() => answerWith(true)}>
                {t("reached")}
              </Button>
              <Button size="sm" variant="secondary" disabled={report.pending} onClick={() => answerWith(false)}>
                {t("notReached")}
              </Button>
            </div>
          ) : (
            <p className="nex-help" role="status">
              {t(answer ? "wellDone" : "nextTime")}
            </p>
          )}
          <WriteError failure={report.failure} code={report.code} />
        </>
      ) : (
        <form
          className="grid justify-items-start gap-3 justify-self-stretch"
          onSubmit={async (event) => {
            event.preventDefault();
            const text = draft.trim();
            if (!text) return;
            const result = await save.run(text);
            if (result?.ok) setGoal(text);
          }}
        >
          <div className="justify-self-stretch">
            <Input label={t("goalLabel")} maxLength={500} value={draft} onChange={(e) => setDraft(e.target.value)} />
          </div>
          <Button type="submit" size="sm" variant="secondary" loading={save.pending} disabled={!draft.trim()}>
            {t("saveGoal")}
          </Button>
          {goal !== null && goal === draft.trim() && (
            <p className="nex-help" role="status">
              {t("goalSaved")}
            </p>
          )}
          <WriteError failure={save.failure} code={save.code} />
        </form>
      )}
    </div>
  );
}
