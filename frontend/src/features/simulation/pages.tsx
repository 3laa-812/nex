import { getFormatter, getLocale, getTranslations } from "next-intl/server";
import { redirect } from "@/shared/i18n/navigation";
import { Card } from "@/shared/ui";
import {
  getRun,
  getSimulation,
  getSkills,
  getTracks,
  listSimulations,
} from "./data.server";
import { DecisionForm, ReflectionForm, StartRunButton } from "./actions";
import { isId, localized, positionIn } from "./model";
import { Button, EmptyState } from "@/shared/ui";
import { Link } from "@/shared/i18n/navigation";
import { PageFrame, PageLink, PageTitle, ReadFailure, SurfaceNotice } from "./ui";

const catalogue = "/simulations";
const intro = (id: string) => `${catalogue}/${id}`;
const result = (id: string) => `${catalogue}/runs/${id}/result`;

export async function SimulationCatalogue() {
  const [locale, t, careerTitle, fmt, list, tracks] = await Promise.all([
    getLocale(),
    getTranslations("simulation"),
    getTranslations("careerFit"),
    getFormatter(),
    listSimulations(),
    getTracks(),
  ]);
  const names = new Map(
    tracks.kind === "ok"
      ? tracks.value.items.map((track) => [track.id, localized(track.name, locale)])
      : [],
  );
  return (
    <PageFrame>
      <PageTitle
        eyebrow={t("practice")}
        title={t("catalogue")}
        summary={t("catalogueIntro")}
      />
      <PageLink href="/career-fit">{careerTitle("title")}</PageLink>
      {list.kind !== "ok" ? (
        <ReadFailure />
      ) : list.value.items.length ? (
        <ul className="grid gap-5 sm:grid-cols-2">
          {list.value.items.map((sim) => {
            const track = sim.trackId ? names.get(sim.trackId) : undefined;
            return (
              <li key={sim.id}>
                <Card className="grid h-full content-start justify-items-start gap-4">
                  {track && (
                    <p className="text-sm font-bold text-accent-text">
                      <bdi>{track}</bdi>
                    </p>
                  )}
                  <h2 className="text-xl font-black">
                    <bdi>{sim.title}</bdi>
                  </h2>
                  {sim.situation && (
                    <p className="text-muted">
                      <bdi>{sim.situation}</bdi>
                    </p>
                  )}
                  {sim.durationMin != null && (
                    <p className="text-sm text-muted">
                      {t("duration", {
                        count: fmt.number(sim.durationMin, { numberingSystem: "latn" }),
                      })}
                    </p>
                  )}
                  <PageLink href={intro(sim.id)} primary>
                    {t("seeDetails")}
                  </PageLink>
                </Card>
              </li>
            );
          })}
        </ul>
      ) : (
        <EmptyState
          title={t("empty")}
          text={t("emptyHint")}
          action={
            <Button size="sm" variant="primary" asChild>
              <Link href="/settings/profile">{t("profile")}</Link>
            </Button>
          }
        />
      )}
    </PageFrame>
  );
}

export async function SimulationIntroduction({
  params,
}: {
  params: Promise<{ simulationId: string }>;
}) {
  const [{ simulationId }, locale, t, fmt] = await Promise.all([
    params,
    getLocale(),
    getTranslations("simulation"),
    getFormatter(),
  ]);
  const data = isId(simulationId)
    ? await getSimulation(simulationId)
    : { kind: "missing" as const };
  const sim = data.kind === "ok" ? data.value : null;
  const [skills, tracks] = await Promise.all([
    getSkills(sim?.skillIds ?? []),
    sim?.trackId ? getTracks() : null,
  ]);
  const track =
    tracks?.kind === "ok"
      ? tracks.value.items.find(({ id }) => id === sim?.trackId)
      : null;
  const num = (n: number) => fmt.number(n, { numberingSystem: "latn" });
  return (
    <PageFrame>
      <PageLink href={catalogue} back>
        {t("catalogue")}
      </PageLink>
      <PageTitle
        eyebrow={t("intro")}
        title={sim ? <bdi>{sim.title}</bdi> : t("intro")}
        summary={sim?.summary && <bdi>{sim.summary}</bdi>}
      />
      {data.kind === "missing" ? (
        <SurfaceNotice title={t("missingSimulation")} />
      ) : !sim ? (
        <ReadFailure />
      ) : (
        <>
          <Card className="grid gap-4">
            <h2 className="text-xl font-bold">{t("scenario")}</h2>
            {sim.situation && (
              <p>
                <bdi>{sim.situation}</bdi>
              </p>
            )}
            {track && (
              <p>
                <bdi>{localized(track.name, locale)}</bdi>
              </p>
            )}
            <div className="flex flex-wrap gap-x-6 gap-y-2 text-muted">
              {sim.durationMin != null && (
                <p>{t("duration", { count: num(sim.durationMin) })}</p>
              )}
              <p>
                {sim.steps.length
                  ? t("stepCount", { count: num(sim.steps.length) })
                  : t("noSteps")}
              </p>
            </div>
            <h3 className="font-bold">{t("skills")}</h3>
            {skills.matches.size > 0 && (
              <ul className="list-disc ps-5">
                {[...skills.matches.values()].map((skill) => (
                  <li key={skill.id}>
                    <bdi>{localized(skill.name, locale)}</bdi>
                  </li>
                ))}
              </ul>
            )}
            {skills.failed ? (
              <p className="text-muted">{t("skillNamesFailed")}</p>
            ) : skills.matches.size < (sim.skillIds?.length ?? 0) ? (
              <p className="text-muted">{t("skillNamesMissing")}</p>
            ) : (
              !skills.matches.size && <p className="text-muted">{t("noSkills")}</p>
            )}
          </Card>
          {sim.steps.length > 0 && <StartRunButton simulationId={sim.id} label={t("start")} />}
        </>
      )}
    </PageFrame>
  );
}

export async function SimulationRunPage({
  params,
  searchParams,
}: {
  params: Promise<{ simulationId: string }>;
  searchParams: Promise<{ runId?: string | string[] }>;
}) {
  const [{ simulationId }, { runId }, locale, t, fmt] = await Promise.all([
    params,
    searchParams,
    getLocale(),
    getTranslations("simulation"),
    getFormatter(),
  ]);
  if (!isId(simulationId))
    return (
      <PageFrame>
        <PageTitle eyebrow={t("practice")} title={t("run")} />
        <SurfaceNotice title={t("missingSimulation")} />
        <PageLink href={catalogue} back>
          {t("catalogue")}
        </PageLink>
      </PageFrame>
    );
  const validRunId = typeof runId === "string" && isId(runId) ? runId : null;
  const [sim, data] = await Promise.all([
    getSimulation(simulationId),
    validRunId ? getRun(validRunId) : null,
  ]);
  const known =
    data?.kind === "ok" && data.value.run.simulationId === simulationId
      ? data.value
      : null;
  if (known?.run.status === "completed" && validRunId)
    redirect({ href: result(validRunId), locale });
  const scenario = sim.kind === "ok" ? sim.value : null;
  const position =
    scenario && known ? positionIn(scenario.steps, known.steps) : ({ kind: "unknown" } as const);
  const startAgain = (
    <StartRunButton simulationId={simulationId} label={t("startAgain")} />
  );
  return (
    <PageFrame narrow>
      <PageLink href={intro(simulationId)} back>
        {t("intro")}
      </PageLink>
      <PageTitle
        eyebrow={t("run")}
        title={scenario ? <bdi>{scenario.title}</bdi> : t("run")}
      />
      {data?.kind === "error" || sim.kind === "error" ? (
        <ReadFailure />
      ) : !scenario ? (
        <SurfaceNotice title={t("missingSimulation")} />
      ) : runId === undefined ? (
        <StartRunButton simulationId={simulationId} label={t("start")} />
      ) : !known || !validRunId ? (
        <SurfaceNotice title={t("missingRun")}>{startAgain}</SurfaceNotice>
      ) : known.run.status === "abandoned" ? (
        <SurfaceNotice title={t("abandoned")}>{startAgain}</SurfaceNotice>
      ) : position.kind === "step" ? (
        <Card className="grid gap-4">
          <p className="m-0 text-sm text-muted">
            {t("decisionNumber", {
              number: fmt.number(known.steps.length + 1, { numberingSystem: "latn" }),
            })}
          </p>
          <DecisionForm
            key={position.step.id}
            simulationId={simulationId}
            runId={validRunId}
            stepId={position.step.id}
            prompt={position.step.prompt}
            options={position.step.options}
          />
        </Card>
      ) : (
        <SurfaceNotice title={t("cannotContinue")}>
          <p className="text-muted">{t("cannotContinueHint")}</p>
          {startAgain}
        </SurfaceNotice>
      )}
    </PageFrame>
  );
}

export async function SimulationResult({
  params,
}: {
  params: Promise<{ runId: string }>;
}) {
  const [{ runId }, t, careerTitle, fmt] = await Promise.all([
    params,
    getTranslations("simulation"),
    getTranslations("careerFit"),
    getFormatter(),
  ]);
  const data = isId(runId) ? await getRun(runId) : { kind: "missing" as const };
  const detail = data.kind === "ok" ? data.value : null;
  const sim =
    detail && isId(detail.run.simulationId)
      ? await getSimulation(detail.run.simulationId)
      : null;
  const num = (n: number) => fmt.number(n, { numberingSystem: "latn" });
  return (
    <PageFrame>
      <PageLink href={catalogue} back>
        {t("catalogue")}
      </PageLink>
      <PageTitle
        eyebrow={t("result")}
        title={sim?.kind === "ok" ? <bdi>{sim.value.title}</bdi> : t("result")}
      />
      {data.kind === "missing" ? (
        <SurfaceNotice title={t("missingRun")} />
      ) : !detail ? (
        <ReadFailure />
      ) : detail.run.status !== "completed" ? (
        <SurfaceNotice
          title={t(detail.run.status === "abandoned" ? "abandoned" : "notCompleted")}
        >
          {detail.run.status === "in_progress" && isId(detail.run.simulationId) && (
            <PageLink
              href={`${intro(detail.run.simulationId)}/run?${new URLSearchParams({ runId })}`}
            >
              {t("runAvailability")}
            </PageLink>
          )}
        </SurfaceNotice>
      ) : (
        <>
          <Card tone="sun" className="grid gap-3">
            <h2 className="text-xl font-bold">{t("completed")}</h2>
            {detail.run.score != null ? (
              <p className="text-2xl font-black">
                {t("score", { value: num(detail.run.score) })}
              </p>
            ) : (
              <p>{t("noScore")}</p>
            )}
            <p>{t("scoreHint")}</p>
            <p>{t("decisionsMade", { count: num(detail.steps.length) })}</p>
          </Card>
          <Card className="grid gap-4">
            <h2 className="m-0 text-xl font-bold">{t("reflection")}</h2>
            <ReflectionForm runId={detail.run.id} />
          </Card>
          <PageLink href="/career-fit">{careerTitle("title")}</PageLink>
        </>
      )}
    </PageFrame>
  );
}
