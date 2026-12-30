import { getLocale, getTranslations } from "next-intl/server";
import { Link } from "@/shared/i18n/navigation";
import { Button, Card, Chip, EmptyState, ErrorState, Heading } from "@/shared/ui";
import { localized } from "@/shared/lib/localized";
import { formatDayTime } from "@/shared/lib/timezone";
import { requireSession } from "@/shared/auth/guards";
import { getEvidence, getProfile, getPublicProfile, getSkills, getSkillState } from "./data.server";
import { confidenceKey, countByKind, isHandle, levelOf, newestFirst } from "./model";

const base = "/evidence";

function Frame({ children }: { children: React.ReactNode }) {
  return <main className="mx-auto grid w-full max-w-5xl gap-8 px-4 py-8 sm:px-8">{children}</main>;
}

function Retry({ href, t }: { href: string; t: Awaited<ReturnType<typeof getTranslations>> }) {
  return (
    <ErrorState
      title={t("readFailed")}
      text={t("readFailedHint")}
      action={
        <Button size="sm" variant="secondary" asChild>
          <a href={href}>{t("retry")}</a>
        </Button>
      }
    />
  );
}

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
      <Frame>
        <Heading>{t("title")}</Heading>
        <Retry href={`/${locale}${base}`} t={t} />
      </Frame>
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
    <Frame>
      <header className="grid max-w-3xl gap-3">
        <p className="font-bold text-accent-text">{t("eyebrow")}</p>
        <Heading>{t("title")}</Heading>
        <p className="max-w-prose text-lg text-muted">{t("intro", { name: me.displayName })}</p>
      </header>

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

      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("skills")}</h2>
        {skillIds.length === 0 ? (
          <p className="text-sm text-muted">{t("noSkills")}</p>
        ) : (
          <ul className="grid gap-3">
            {skillIds.map((id) => {
              const skill = skills.matches.get(id);
              const state = stateBySkill.get(id);
              const level = state ? levelOf(state.level) : null;
              return (
                <li key={id} className="grid gap-1">
                  <span className="font-bold">
                    <bdi>{skill ? localized(skill.name, locale) : t("unknownSkill")}</bdi>
                  </span>
                  <span className="text-sm text-muted">
                    {level ? t("levelValue", { level }) : t("levelUnknown")} ·{" "}
                    {t("evidenceForSkill", { count: evidenceCount.get(id) ?? 0 })}
                  </span>
                  <span className="text-sm text-muted">
                    {t("confidenceValue", { value: Math.round((state?.confidence ?? 0) * 100) })}
                  </span>
                </li>
              );
            })}
          </ul>
        )}
      </Card>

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
                  <span className="text-muted">{formatDayTime(row.occurredAt, locale, null)}</span>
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
        <h2 className="text-lg font-bold">{t("visibility")}</h2>
        <p className="text-sm text-muted">{t("visibilityMissing")}</p>
        <p className="text-sm text-muted">{t("publicHint")}</p>
      </Card>
    </Frame>
  );
}

export async function PublicProfilePage({ handle }: { handle: string }) {
  const locale = await getLocale();
  const t = await getTranslations("evidence");
  if (!isHandle(handle)) {
    return (
      <Frame>
        <Heading>{t("profileUnavailable")}</Heading>
        <EmptyState title={t("profileUnavailable")} text={t("profileUnavailableHint")} />
      </Frame>
    );
  }
  const profile = await getPublicProfile(handle);
  if (profile.kind === "missing") {
    return (
      <Frame>
        <Heading>{t("profileUnavailable")}</Heading>
        <EmptyState title={t("profileUnavailable")} text={t("profileUnavailableHint")} />
      </Frame>
    );
  }
  if (profile.kind !== "ok") {
    return (
      <Frame>
        <Heading>{t("profileUnavailable")}</Heading>
        <Retry href={`/${locale}/u/${handle}`} t={t} />
      </Frame>
    );
  }
  const value = profile.value;
  const confidence = (word: string) => t(confidenceKey(word));
  return (
    <Frame>
      <header className="grid max-w-3xl gap-3">
        <p className="font-bold text-accent-text">{t("publicEyebrow")}</p>
        <Heading>{value.name}</Heading>
        {value.headline && <p className="max-w-prose text-lg text-muted">{value.headline}</p>}
        <p className="text-sm text-muted">{t("handleValue", { handle: value.handle })}</p>
      </header>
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
                  <Chip tone="surface">{confidence(skill.confidence)}</Chip>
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
    </Frame>
  );
}
