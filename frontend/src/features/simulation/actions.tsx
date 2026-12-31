"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { createRun, submitReflection, submitStep, type Reflection } from "@/shared/api/simulation";
import { useRouter } from "@/shared/i18n/navigation";
import { useMutation } from "@/shared/lib/use-mutation";
import { Button, Checkbox, ChoiceGroup, RadioCards, Textarea, WriteError } from "@/shared/ui";

export function StartRunButton({ simulationId, label }: { simulationId: string; label: string }) {
  const router = useRouter();
  const { run, pending, done, failure, code } = useMutation(
    useCallback((id: string) => createRun(id), []),
  );
  return (
    <div className="grid justify-items-start gap-2">
      <Button
        size="sm"
        loading={pending || done}
        onClick={async () => {
          const result = await run(simulationId);
          if (result?.ok) {
            router.push(`/simulations/${simulationId}/run?runId=${result.value.id}`);
          }
        }}
      >
        {label}
      </Button>
      <WriteError failure={failure} code={code} />
    </div>
  );
}

/** One decision. Mount it with `key={stepId}` so a new step starts unselected. */
export function DecisionForm({
  simulationId,
  runId,
  stepId,
  prompt,
  options,
}: {
  simulationId: string;
  runId: string;
  stepId: string;
  prompt: string;
  options: readonly { id: string; label: string }[];
}) {
  const t = useTranslations("simulation");
  const router = useRouter();
  const [choice, setChoice] = useState<string | null>(null);
  const { run, pending, done, failure, code } = useMutation(
    useCallback((optionId: string) => submitStep(runId, stepId, optionId), [runId, stepId]),
  );
  return (
    <form
      className="grid justify-items-start gap-4"
      onSubmit={async (event) => {
        event.preventDefault();
        if (!choice) return;
        const result = await run(choice);
        if (!result?.ok) return;
        if (result.value.result?.terminal === true) {
          router.push(`/simulations/runs/${runId}/result`);
        } else {
          router.replace(`/simulations/${simulationId}/run?runId=${runId}`);
          router.refresh();
        }
      }}
    >
      <RadioCards
        legend={prompt}
        options={options.map((option) => ({ value: option.id, label: option.label }))}
        value={choice}
        onChange={setChoice}
      />
      <p className="nex-help">{t("decisionFinal")}</p>
      <Button type="submit" size="sm" loading={pending || done} disabled={!choice}>
        {t("confirmDecision")}
      </Button>
      <WriteError failure={failure} code={code} />
    </form>
  );
}

const SCALE = ["1", "2", "3", "4", "5"] as const;
type Point = (typeof SCALE)[number];

export function ReflectionForm({ runId }: { runId: string }) {
  const t = useTranslations("simulation");
  const router = useRouter();
  const [enjoyed, setEnjoyed] = useState<Point | null>(null);
  const [stress, setStress] = useState<Point | null>(null);
  const [repeat, setRepeat] = useState(false);
  const [note, setNote] = useState("");
  const { run, pending, done, failure, code } = useMutation(
    useCallback((body: Reflection) => submitReflection(runId, body), [runId]),
  );
  const points = SCALE.map((value) => ({ value, label: value }));
  if (done) {
    return (
      <div className="grid justify-items-start gap-3">
        <p role="status">{t("reflectionSaved")}</p>
        <Button size="sm" onClick={() => router.push("/career-fit")}>
          {t("seeFit")}
        </Button>
      </div>
    );
  }
  return (
    <form
      className="grid justify-items-start gap-4"
      onSubmit={async (event) => {
        event.preventDefault();
        if (!enjoyed || !stress) return;
        await run({
          enjoyed: Number(enjoyed),
          stress: Number(stress),
          repeatIt: repeat,
          note: note.trim() || undefined,
        });
      }}
    >
      <ChoiceGroup legend={t("enjoyed")} options={points} value={enjoyed} onChange={setEnjoyed} />
      <ChoiceGroup legend={t("stress")} options={points} value={stress} onChange={setStress} />
      <Checkbox label={t("repeatIt")} checked={repeat} onChange={(e) => setRepeat(e.target.checked)} />
      <Textarea label={t("note")} rows={3} maxLength={1000} value={note} onChange={(e) => setNote(e.target.value)} />
      <Button type="submit" size="sm" loading={pending} disabled={!enjoyed || !stress}>
        {t("saveReflection")}
      </Button>
      <WriteError failure={failure} code={code} />
    </form>
  );
}
