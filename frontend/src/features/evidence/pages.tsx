import { getLocale, getTranslations } from "next-intl/server";
import { Link } from "@/shared/i18n/navigation";
import {
  Button,
  Card,
  Chip,
  ConfidenceStars,
  EmptyState,
  PageHeader,
  PageShell,
  RetryState,
  SkillCard,
} from "@/shared/ui";
import { localized } from "@/shared/lib/localized";
import { formatDayTime } from "@/shared/lib/timezone";
import { requireSession } from "@/shared/auth/guards";
import { getSkills } from "@/shared/api/catalogue.server";
import { VisibilityForm } from "./actions";
import { getEvidence, getProfile, getPublicProfile, getSkillState } from "./data.server";
import { confidenceKey, confidenceWord, countByKind, isHandle, levelOf, newestFirst } from "./model";

const STARS = { low: 1, medium: 2, high: 3 } as const;

export async function EvidencePage() {
  const locale = await getLocale();
  const t = await getTranslations("evidence");
  const me = await requireSession(locale);
  const [evidence, states, profile] = await Promise.all([
    getEvidence(),
    getSkillState(),
    getProfile(),
  ]);
  if (evidence.kind !== "ok") {
    return (
      <PageShell>
        <PageHeader title={t("title")} />
        <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
      </PageShell>
    );
  }
  const rows = newestFirst(evidence.value.items);
  const counts = countByKind(rows);
  const stateBySkill = new Map(
    states.kind === "ok" ? states.value.items.map((item) => [item.skillId, item]) : [],
  );
  const skillIds = [...new Set(rows.map((row) => row.skillId))];
  const skills = await getSkills(skillIds);
  const evidenceCount = new Map<string, number>();
  for (const row of rows) evidenceCount.set(row.skillId, (evidenceCount.get(row.skillId) ?? 0) + 1);
  const targetRole = profile.kind === "ok" ? profile.value.targetRoleId : null;

  return (
    <PageShell>
      <PageHeader eyebrow={t("eyebrow")} title={t("title")} summary={t("intro", { name: me.displayName })} />

      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("summary")}</h2>
        <p className="text-sm">
          {t("verifiedCount", { count: rows.length })}
        </p>
        {targetRole ? (
          <p className="text-sm text-muted">{t("targetSet")}</p>
        ) : (
          <p className="text-sm text-muted">{t("targetMissing")}</p>
        )}
        <ul className="flex flex-wrap gap-2 text-sm">
          {[...counts.entries()].map(([kind, count]) => (
            <li key={kind}>
              <Chip tone="surface">
                {t(`kind_${kind}`)} · {count}
              </Chip>
            </li>
          ))}
        </ul>
        <p className="text-sm text-muted">{t("confidenceHelp")}</p>
      </Card>

      <section className="grid gap-4" aria-labelledby="skills-title">
        <h2 id="skills-title" className="m-0 text-lg font-bold">
          {t("skills")}
        </h2>
        {skillIds.length === 0 ? (
          <p className="text-sm text-muted">{t("noSkills")}</p>
        ) : (
          <ul className="grid gap-6 sm:grid-cols-2">
            {skillIds.map((id) => {
              const name = localized(skills.matches.get(id)?.name, locale) || t("unknownSkill");
              const state = stateBySkill.get(id);
              const level = state ? levelOf(state.level) : null;
              const word = confidenceWord(state?.confidence);
              const summary = `${level ? t("levelValue", { level }) : t("levelUnknown")} · ${t(
                "evidenceForSkill",
                { count: evidenceCount.get(id) ?? 0 },
              )}`;
              return (
                <li key={id} className="grid">
                  {word === "none" ? (
                    <Card className="grid content-start gap-2">
                      <h3 className="m-0 text-lg font-black">
                        <bdi>{name}</bdi>
                      </h3>
                      <p className="m-0 text-sm text-muted">
                        {t("confidence_none")} · {summary}
                      </p>
                    </Card>
                  ) : (
                    <SkillCard
                      title={name}
                      level={STARS[word]}
                      levelLabel={t(confidenceKey(word))}
                      summary={summary}
                      evidenceTitle={t("records")}
                      evidence={rows
                        .filter((row) => row.skillId === id)
                        .slice(0, 4)
                        .map((row) => ({
                          title: t(`kind_${row.kind}`),
                          meta: formatDayTime(row.occurredAt, locale, me.timezone),
                        }))}
                      showLabel={t("showEvidence")}
                      backLabel={t("hideEvidence")}
                    />
                  )}
                </li>
              );
            })}
          </ul>
        )}
      </section>

      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("records")}</h2>
        {rows.length === 0 ? (
          <EmptyState title={t("empty")} text={t("emptyHint")} />
        ) : (
          <ol className="grid gap-3">
            {rows.map((row) => (
              <li key={row.id} className="grid gap-1 border-s-2 border-line pe-2 ps-3">
                <span className="flex flex-wrap items-center gap-2 text-sm">
                  <Chip tone="surface">{t(`kind_${row.kind}`)}</Chip>
                  <span className="text-muted">{formatDayTime(row.occurredAt, locale, me.timezone)}</span>
                </span>
                <span className="text-sm">
                  {t("levelValue", { level: levelOf(row.level) ?? 1 })}
                  {row.reviewerName ? ` · ${t("reviewedBy", { name: row.reviewerName })}` : ""}
                </span>
                {row.submissionId && (
                  <Button size="sm" variant="secondary" asChild>
                    <Link href={`/submissions/${row.submissionId}`} className="w-fit">
                      {t("openSubmission")}
                    </Link>
                  </Button>
                )}
              </li>
            ))}
          </ol>
        )}
      </Card>

      <Card className="grid gap-3">
        <h2 className="m-0 text-lg font-bold">{t("visibilityTitle")}</h2>
        <VisibilityForm handle={me.handle ?? null} />
      </Card>
    </PageShell>
  );
}

export async function PublicProfilePage({ handle }: { handle: string }) {
  const locale = await getLocale();
  const t = await getTranslations("evidence");
  if (!isHandle(handle)) {
    return (
      <PageShell>
        <EmptyState title={t("profileUnavailable")} text={t("profileUnavailableHint")} />
      </PageShell>
    );
  }
  const profile = await getPublicProfile(handle);
  if (profile.kind === "missing") {
    return (
      <PageShell>
        <EmptyState title={t("profileUnavailable")} text={t("profileUnavailableHint")} />
      </PageShell>
    );
  }
  if (profile.kind !== "ok") {
    return (
      <PageShell>
        <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
      </PageShell>
    );
  }
  const value = profile.value;
  return (
    <PageShell>
      <PageHeader eyebrow={t("publicEyebrow")} title={value.name} summary={value.headline}>
        <p className="m-0 text-sm text-muted">{t("handleValue", { handle: value.handle })}</p>
      </PageHeader>
      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("publicSkills")}</h2>
        {value.skills.length === 0 ? (
          <p className="text-sm text-muted">{t("publicNoSkills")}</p>
        ) : (
          <ul className="grid gap-3">
            {value.skills.map((skill) => (
              <li key={skill.id} className="grid gap-1">
                <span className="font-bold">
                  <bdi>{skill.name}</bdi>
                </span>
                <span className="flex flex-wrap items-center gap-2 text-sm text-muted">
                  {skill.confidence === "none" ? (
                    <Chip>{t("confidence_none")}</Chip>
                  ) : (
                    <ConfidenceStars level={STARS[skill.confidence]} label={t(confidenceKey(skill.confidence))} />
                  )}
                  <span>{t("publicEvidence", { count: skill.evidenceCount })}</span>
                  {skill.processVerified && <Chip tone="sun">{t("processVerified")}</Chip>}
                </span>
                {skill.lastEvidenceAt && (
                  <span className="text-sm text-muted">
                    {t("lastEvidence", { when: formatDayTime(skill.lastEvidenceAt, locale, null) })}
                  </span>
                )}
              </li>
            ))}
          </ul>
        )}
        <p className="text-sm text-muted">{t("publicNote")}</p>
      </Card>
    </PageShell>
  );
}
