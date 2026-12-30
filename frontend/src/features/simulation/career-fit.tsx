import { getFormatter, getLocale, getTranslations } from "next-intl/server";
import { Card } from "@/shared/ui";
import {
  getFit,
  getGap,
  getProfile,
  getRole,
  getSkills,
  getSkillState,
  getTracks,
} from "./data.server";
import { isId, localized, supportedGap } from "./model";
import { PageFrame, PageLink, PageTitle, ReadFailure, SurfaceNotice } from "./ui";

export async function CareerFitPage() {
  const [locale, t, fmt, fit, profile, skills] = await Promise.all([
    getLocale(),
    getTranslations("careerFit"),
    getFormatter(),
    getFit(),
    getProfile(),
    getSkillState(),
  ]);
  const target = profile.kind === "ok" ? profile.value.targetRoleId : null;
  const [roleLookup, gap, tracks] = await Promise.all([
    target && isId(target) ? getRole(target) : null,
    target && isId(target) ? getGap(target) : null,
    fit.kind === "ok" && fit.value.ready && fit.value.tracks?.length ? getTracks() : null,
  ]);
  const role = roleLookup?.role;
  const gaps = gap?.kind === "ok" ? gap.value.items : [];
  const gapBySkill = new Map(gaps.map((item) => [item.skillId, item]));
  const requirements = role?.skills.length ? role.skills : gaps;
  const states = new Map(
    skills.kind === "ok" ? skills.value.items.map((item) => [item.skillId, item]) : [],
  );
  const names = await getSkills([...new Set(requirements.map(({ skillId }) => skillId))]);
  const trackNames = new Map(
    tracks?.kind === "ok"
      ? tracks.value.items.map((track) => [track.id, localized(track.name, locale)])
      : [],
  );
  const namedTracks =
    fit.kind === "ok"
      ? (fit.value.tracks ?? []).flatMap((track) => {
          const name = trackNames.get(track.trackId);
          return name ? [{ ...track, name }] : [];
        })
      : [];
  const numerals = { numberingSystem: "latn" } as const;
  const num = (n: number) => fmt.number(n, { ...numerals, maximumFractionDigits: 2 });
  const retry = `/${locale}/career-fit`;

  return (
    <PageFrame>
      <PageLink href="/simulations" back>
        {t("simulations")}
      </PageLink>
      <PageTitle eyebrow={t("exploration")} title={t("title")} summary={t("intro")} />
      {fit.kind !== "ok" ? (
        <ReadFailure href={retry} />
      ) : (
        <>
          <Card tone="sun" className="grid justify-items-start gap-3">
            <h2 className="text-xl font-bold">
              {t(fit.value.ready ? "patterns" : "notReady")}
            </h2>
            <p>{t("reflectedCount", { count: num(fit.value.basedOnRuns) })}</p>
            {!fit.value.ready && fit.value.runsNeeded != null && (
              <p>{t("runsNeeded", { count: num(fit.value.runsNeeded) })}</p>
            )}
            <p>{t(fit.value.ready ? "fitMethod" : "notReadyHint")}</p>
            {!fit.value.ready && (
              <PageLink href="/simulations" primary>
                {t("simulations")}
              </PageLink>
            )}
          </Card>
          {fit.value.ready && (
            <div className="grid gap-5 md:grid-cols-2">
              <SurfaceNotice title={t("trackSignals")}>
                {namedTracks.length > 0 && (
                  <ul className="grid w-full gap-2">
                    {namedTracks.map((track) => (
                      <li
                        key={track.trackId}
                        className="flex flex-wrap justify-between gap-2"
                      >
                        <bdi>{track.name}</bdi>
                        <span className="font-bold">
                          {t("fitScore", { score: num(track.score) })}
                        </span>
                      </li>
                    ))}
                  </ul>
                )}
                {!fit.value.tracks?.length ? (
                  <p className="text-muted">{t("noTrackSignals")}</p>
                ) : (
                  namedTracks.length < fit.value.tracks.length && (
                    <p className="text-muted">
                      {t(
                        tracks?.kind === "ok" ? "trackNamesMissing" : "trackNamesFailed",
                      )}
                    </p>
                  )
                )}
              </SurfaceNotice>
              <SurfaceNotice title={t("situations")}>
                {fit.value.situations?.length ? (
                  <ul className="grid w-full gap-4">
                    {fit.value.situations.map((item) => (
                      <li key={item.situation} className="grid gap-1">
                        <p className="font-bold">
                          <bdi>{item.situation}</bdi>
                        </p>
                        <p className="text-muted">
                          {t("situationRatings", {
                            enjoyed: num(item.avgEnjoyed),
                            stress: num(item.avgStress),
                          })}
                        </p>
                      </li>
                    ))}
                  </ul>
                ) : (
                  <p className="text-muted">{t("noSituations")}</p>
                )}
              </SurfaceNotice>
            </div>
          )}
        </>
      )}
      {profile.kind === "error" ? (
        <ReadFailure href={retry} />
      ) : (
        <section aria-labelledby="target-role" className="grid gap-4">
          <h2 id="target-role" className="text-2xl font-black">
            {t("targetRole")}
          </h2>
          {!target ? (
            <SurfaceNotice title={t("noTarget")}>
              <p className="text-muted">{t("noTargetHint")}</p>
              <PageLink href="/settings/profile">{t("profile")}</PageLink>
            </SurfaceNotice>
          ) : (
            <>
              <Card className="grid gap-2">
                {role ? (
                  <h3 className="text-xl font-bold">
                    <bdi>{localized(role.name, locale)}</bdi>
                  </h3>
                ) : (
                  <p className="text-muted">
                    {t(roleLookup?.failed ? "roleNameFailed" : "roleNameMissing")}
                  </p>
                )}
                <p className="text-muted">{t("skillMethod")}</p>
              </Card>
              {(gap?.kind === "error" || skills.kind === "error") && (
                <ReadFailure href={retry} />
              )}
              {requirements.length > 0 ? (
                <ul className="grid gap-4 sm:grid-cols-2">
                  {requirements.map((item, index) => {
                    const { skillId } = item;
                    const state = states.get(skillId);
                    const projection = gapBySkill.get(skillId);
                    const knownGap =
                      projection?.requiredLevel === item.requiredLevel
                        ? supportedGap(projection, state)
                        : undefined;
                    const skill = names.matches.get(skillId);
                    return (
                      <li key={skillId}>
                        <Card className="grid h-full gap-3">
                          <h3 className="text-xl font-bold">
                            {skill ? (
                              <bdi>{localized(skill.name, locale)}</bdi>
                            ) : (
                              t("unnamedSkill", { index: num(index + 1) })
                            )}
                          </h3>
                          <dl className="grid gap-2 text-sm">
                            <div>
                              <dt className="font-bold">{t("required")}</dt>
                              <dd>{t("level", { value: num(item.requiredLevel) })}</dd>
                            </div>
                            <div>
                              <dt className="font-bold">{t("current")}</dt>
                              <dd>
                                {state
                                  ? t("level", { value: num(state.level) })
                                  : t(
                                      skills.kind === "ok" ? "noEvidence" : "unavailable",
                                    )}
                              </dd>
                            </div>
                            <div>
                              <dt className="font-bold">{t("gap")}</dt>
                              <dd>
                                {knownGap != null ? num(knownGap) : t("unavailable")}
                              </dd>
                            </div>
                            {state?.confidence != null && (
                              <div>
                                <dt className="font-bold">{t("confidence")}</dt>
                                <dd>
                                  {t("confidenceValue", { value: num(state.confidence) })}
                                </dd>
                              </div>
                            )}
                            {state && Number.isFinite(Date.parse(state.updatedAt)) && (
                              <div>
                                <dt className="font-bold">{t("updated")}</dt>
                                <dd>
                                  <time dateTime={state.updatedAt}>
                                    {fmt.dateTime(new Date(state.updatedAt), {
                                      ...numerals,
                                      dateStyle: "medium",
                                      timeZone: "Africa/Cairo",
                                    })}
                                  </time>
                                </dd>
                              </div>
                            )}
                          </dl>
                        </Card>
                      </li>
                    );
                  })}
                </ul>
              ) : (
                gap?.kind !== "error" && <SurfaceNotice title={t("noRoleSkills")} />
              )}
            </>
          )}
        </section>
      )}
    </PageFrame>
  );
}
