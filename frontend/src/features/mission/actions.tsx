"use client";

import { useCallback, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { appendProcessLog, createTeam, enroll, joinTeam, leaveTeam, resubmit, type ProcessKind } from "@/shared/api/mission";
import { useRouter } from "@/shared/i18n/navigation";
import { useMutation } from "@/shared/lib/use-mutation";
import { Button, ChoiceGroup, Input, Textarea, WriteError } from "@/shared/ui";
import { PROCESS_KINDS } from "./model";

/** Enroll the caller, then open the workspace where the work is submitted. */
export function EnrollButton({ missionId }: { missionId: string }) {
  const t = useTranslations("mission");
  const router = useRouter();
  const { run, pending, done, failure, code } = useMutation(
    useCallback((id: string, key: string) => enroll(id, key), []),
  );
  const start = async () => {
    if ((await run(missionId))?.ok) router.push(`/missions/${missionId}/submit`);
  };
  return (
    <div className="grid justify-items-start gap-2">
      <Button size="sm" loading={pending || done} onClick={start}>
        {t("enroll")}
      </Button>
      <WriteError failure={failure} code={code} />
    </div>
  );
}

/** Create a team, which also enrolls the caller, then open the workspace. */
export function CreateTeamForm({ missionId, maxMembers }: { missionId: string; maxMembers: number }) {
  const t = useTranslations("mission");
  const [name, setName] = useState("");
  const [teamId, setTeamId] = useState<string>();
  const { run, pending, done, failure, code } = useMutation(
    useCallback((value: string, key: string) => createTeam(missionId, value, key), [missionId]),
  );
  if (teamId) return <TeamInvite missionId={missionId} teamId={teamId} />;
  return (
    <form
      className="grid justify-items-start gap-3"
      onSubmit={async (event) => {
        event.preventDefault();
        if (!name.trim()) return;
        const result = await run(name.trim());
        if (result?.ok) setTeamId(result.value.id);
      }}
    >
      <Input
        label={t("teamName")}
        help={t("teamNameHelp", { max: maxMembers })}
        value={name}
        maxLength={80}
        onChange={(event) => setName(event.target.value)}
      />
      <Button type="submit" size="sm" loading={pending || done} disabled={!name.trim()}>
        {t("createTeam")}
      </Button>
      <WriteError failure={failure} code={code} />
    </form>
  );
}

/** There is no team list, so teammates join from a link the creator shares. */
function TeamInvite({ missionId, teamId }: { missionId: string; teamId: string }) {
  const t = useTranslations("mission");
  const locale = useLocale();
  const router = useRouter();
  const [copied, setCopied] = useState(false);
  const path = `/${locale}/teams/${teamId}/join`;
  return (
    <div className="grid justify-items-start gap-3">
      <p className="m-0" role="status">
        {t("teamCreated")}
      </p>
      <Input label={t("inviteLink")} help={t("inviteHelp")} ltrData readOnly value={path} />
      <div className="flex flex-wrap gap-3">
        <Button
          size="sm"
          variant="secondary"
          onClick={async () => {
            try {
              await navigator.clipboard.writeText(window.location.origin + path);
              setCopied(true);
            } catch {
              // The link stays selectable in the field above.
            }
          }}
        >
          {copied ? t("copied") : t("copyLink")}
        </Button>
        <Button size="sm" onClick={() => router.push(`/missions/${missionId}/submit`)}>
          {t("goToWorkspace")}
        </Button>
      </div>
    </div>
  );
}

export function JoinTeamButton({ teamId }: { teamId: string }) {
  const t = useTranslations("mission");
  const router = useRouter();
  const { run, pending, done, failure, code } = useMutation(
    useCallback((id: string, key: string) => joinTeam(id, key), []),
  );
  return (
    <div className="grid justify-items-start gap-2">
      <Button
        size="sm"
        loading={pending || done}
        onClick={async () => {
          const result = await run(teamId);
          if (result?.ok) router.push(`/missions/${result.value.missionId}/submit`);
        }}
      >
        {t("joinTeam")}
      </Button>
      <WriteError failure={failure} code={code} />
    </div>
  );
}

export function LeaveTeamButton({ teamId }: { teamId: string }) {
  const t = useTranslations("mission");
  const router = useRouter();
  const { run, pending, failure, code } = useMutation(useCallback((id: string) => leaveTeam(id), []));
  const leave = async () => {
    if ((await run(teamId))?.ok) router.refresh();
  };
  return (
    <div className="grid justify-items-start gap-2">
      <Button size="sm" variant="secondary" loading={pending} onClick={leave}>
        {t("leaveTeam")}
      </Button>
      <WriteError failure={failure} code={code} />
    </div>
  );
}

/** One entry at a time, never discarded on failure. */
export function ProcessLogForm({ submissionId }: { submissionId: string }) {
  const t = useTranslations("mission");
  const router = useRouter();
  const [kind, setKind] = useState<ProcessKind>("decision");
  const [text, setText] = useState("");
  const { run, pending, done, failure, code } = useMutation(
    useCallback(
      (entry: { kind: ProcessKind; text: string }, key: string) =>
        appendProcessLog(submissionId, entry.kind, entry.text, key),
      [submissionId],
    ),
  );
  return (
    <form
      className="grid justify-items-start gap-3"
      onSubmit={async (event) => {
        event.preventDefault();
        if (!text.trim()) return;
        if ((await run({ kind, text: text.trim() }))?.ok) {
          setText("");
          router.refresh();
        }
      }}
    >
      <ChoiceGroup
        legend={t("entryKind")}
        options={PROCESS_KINDS.map((option) => ({ value: option, label: t(`kind_${option}`) }))}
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
      <Button type="submit" size="sm" loading={pending} disabled={!text.trim()}>
        {t("addEntry")}
      </Button>
      {done && (
        <p className="nex-help" role="status">
          {t("writeDone")}
        </p>
      )}
      <WriteError failure={failure} code={code} />
    </form>
  );
}

export function ResubmitButton({ submissionId }: { submissionId: string }) {
  const t = useTranslations("mission");
  const router = useRouter();
  const { run, pending, failure, code } = useMutation(useCallback((id: string) => resubmit(id), []));
  const send = async () => {
    if ((await run(submissionId))?.ok) router.refresh();
  };
  return (
    <div className="grid justify-items-start gap-2">
      <Button size="sm" loading={pending} onClick={send}>
        {t("resubmit")}
      </Button>
      <WriteError failure={failure} code={code} />
    </div>
  );
}
