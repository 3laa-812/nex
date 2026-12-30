"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { useRouter } from "@/shared/i18n/navigation";
import { Button, ChoiceGroup, Input, Textarea } from "@/shared/ui";
import { appendProcessLog, createTeam, enroll, leaveTeam, resubmit, type ProcessKind } from "@/shared/api/mission";

type State = "idle" | "busy" | "done" | "conflict" | "failed";

function useWrite() {
  const router = useRouter();
  const [state, setState] = useState<State>("idle");
  const run = async (action: () => Promise<{ ok: boolean; conflict?: boolean }>) => {
    setState("busy");
    const result = await action();
    if (result.ok) {
      setState("done");
      router.refresh();
    } else setState(result.conflict ? "conflict" : "failed");
  };
  return { state, run };
}

function Feedback({ state }: { state: State }) {
  const t = useTranslations("mission");
  if (state === "idle" || state === "busy") return null;
  return (
    <p className={state === "done" ? "nex-help" : "nex-error"} role="status">
      {state === "done" ? t("writeDone") : state === "conflict" ? t("writeConflict") : t("writeFailed")}
    </p>
  );
}

/** Enroll the caller. The contract is idempotent, so a retry is safe. */
export function EnrollButton({ missionId }: { missionId: string }) {
  const t = useTranslations("mission");
  const { state, run } = useWrite();
  return (
    <div className="grid justify-items-start gap-2">
      <Button
        size="sm"
        loading={state === "busy"}
        onClick={() =>
          run(async () => {
            const result = await enroll(missionId);
            return { ok: result.ok, conflict: !result.ok && result.reason === "conflict" };
          })
        }
      >
        {t("enroll")}
      </Button>
      <Feedback state={state} />
    </div>
  );
}

/** Create a team and enroll the caller in it. */
export function CreateTeamForm({ missionId, maxMembers }: { missionId: string; maxMembers: number }) {
  const t = useTranslations("mission");
  const [name, setName] = useState("");
  const { state, run } = useWrite();
  return (
    <form
      className="grid justify-items-start gap-3"
      onSubmit={(event) => {
        event.preventDefault();
        if (!name.trim()) return;
        run(async () => {
          const result = await createTeam(missionId, name.trim());
          return { ok: result.ok, conflict: !result.ok && result.reason === "conflict" };
        });
      }}
    >
      <Input
        label={t("teamName")}
        help={t("teamNameHelp", { max: maxMembers })}
        value={name}
        maxLength={80}
        onChange={(event) => setName(event.target.value)}
      />
      <Button type="submit" size="sm" loading={state === "busy"} disabled={!name.trim()}>
        {t("createTeam")}
      </Button>
      <Feedback state={state} />
    </form>
  );
}

export function LeaveTeamButton({ teamId }: { teamId: string }) {
  const t = useTranslations("mission");
  const { state, run } = useWrite();
  return (
    <div className="grid justify-items-start gap-2">
      <Button
        size="sm"
        variant="secondary"
        loading={state === "busy"}
        onClick={() =>
          run(async () => {
            const result = await leaveTeam(teamId);
            return { ok: result.ok, conflict: !result.ok && result.reason === "conflict" };
          })
        }
      >
        {t("leaveTeam")}
      </Button>
      <Feedback state={state} />
    </div>
  );
}

const KINDS: ProcessKind[] = ["decision", "attempt", "blocker", "note", "tradeoff"];

/** One entry at a time, never discarded on failure. */
export function ProcessLogForm({ submissionId }: { submissionId: string }) {
  const t = useTranslations("mission");
  const [kind, setKind] = useState<ProcessKind>("decision");
  const [text, setText] = useState("");
  const { state, run } = useWrite();
  return (
    <form
      className="grid justify-items-start gap-3"
      onSubmit={(event) => {
        event.preventDefault();
        if (!text.trim()) return;
        run(async () => {
          const result = await appendProcessLog(submissionId, kind, text.trim());
          if (result.ok) setText("");
          return { ok: result.ok, conflict: !result.ok && result.reason === "conflict" };
        });
      }}
    >
      <ChoiceGroup
        legend={t("entryKind")}
        options={KINDS.map((option) => ({ value: option, label: t(`kind_${option}`) }))}
        value={kind}
        onChange={setKind}
      />
      <Textarea
        label={t("entryText")}
        help={t("entryTextHelp")}
        rows={3}
        maxLength={4000}
        value={text}
        onChange={(event) => setText(event.target.value)}
      />
      <Button type="submit" size="sm" loading={state === "busy"} disabled={!text.trim()}>
        {t("addEntry")}
      </Button>
      <Feedback state={state} />
    </form>
  );
}

export function ResubmitButton({ submissionId }: { submissionId: string }) {
  const t = useTranslations("mission");
  const { state, run } = useWrite();
  return (
    <div className="grid justify-items-start gap-2">
      <Button
        size="sm"
        loading={state === "busy"}
        onClick={() =>
          run(async () => {
            const result = await resubmit(submissionId);
            return { ok: result.ok, conflict: !result.ok && result.reason === "conflict" };
          })
        }
      >
        {t("resubmit")}
      </Button>
      <Feedback state={state} />
    </div>
  );
}
