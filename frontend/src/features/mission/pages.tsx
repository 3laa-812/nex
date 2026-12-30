import { getLocale, getTranslations } from "next-intl/server";
import { Link } from "@/shared/i18n/navigation";
import { Button, Card, Chip, EmptyState, ErrorState, Heading } from "@/shared/ui";
import { CreateTeamForm, EnrollButton } from "./actions";
import { getMission, getSkills, getTracks, listMissions } from "./data.server";
import { difficultyLevel, type MissionFilters } from "./model";
import { localized } from "@/shared/lib/localized";

const base = "/missions";

function Frame({ children }: { children: React.ReactNode }) {
  return <main className="mx-auto grid w-full max-w-5xl gap-8 px-4 py-8 sm:px-8">{children}</main>;
}

function Title({ eyebrow, title, summary }: { eyebrow: string; title: string; summary?: string }) {
  return (
    <header className="grid max-w-3xl gap-3">
      <p className="font-bold text-accent-text">{eyebrow}</p>
      <Heading>{title}</Heading>
      {summary && <p className="max-w-prose text-lg text-muted">{summary}</p>}
    </header>
  );
}

function Retry({ href, title, text, action }: { href: string; title: string; text: string; action: string }) {
  return (
    <ErrorState
      title={title}
      text={text}
      action={
        <Button size="sm" variant="secondary" asChild>
          <a href={href}>{action}</a>
        </Button>
      }
    />
  );
}

export async function MissionCatalogue({ filters }: { filters: MissionFilters }) {
  const [locale, t, list, tracks] = await Promise.all([
    getLocale(),
    getTranslations("mission"),
    listMissions(filters),
    getTracks(),
  ]);
  const skills = await getSkills(
    [...new Set(list.kind === "ok" ? list.value.items.flatMap((item) => item.skillIds) : [])],
  );
  const skillName = (id: string) => {
    const skill = skills.matches.get(id);
    return skill ? localized(skill.name, locale) : null;
  };
  const active = filters.trackId ?? null;
  return (
    <Frame>
      <Title eyebrow={t("practice")} title={t("catalogue")} summary={t("catalogueIntro")} />
      {tracks.kind === "ok" && tracks.value.items.length > 0 && (
        <nav aria-label={t("filters")} className="flex flex-wrap gap-2">
          <Button size="sm" variant={active ? "secondary" : "primary"} asChild>
            <Link href={base}>{t("allTracks")}</Link>
          </Button>
          {tracks.value.items.map((track) => (
            <Button
              key={track.id}
              size="sm"
              variant={active === track.id ? "primary" : "secondary"}
              asChild
            >
              <Link href={`${base}?trackId=${track.id}`}>{localized(track.name, locale)}</Link>
            </Button>
          ))}
        </nav>
      )}
      {list.kind !== "ok" ? (
        <Retry href={`/${locale}${base}`} title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
      ) : list.value.items.length === 0 ? (
        <EmptyState
          title={t("empty")}
          text={active ? t("emptyFiltered") : t("emptyHint")}
          action={
            active ? (
              <Button size="sm" variant="secondary" asChild>
                <Link href={base}>{t("resetFilters")}</Link>
              </Button>
            ) : undefined
          }
        />
      ) : (
        <ul className="grid gap-5 sm:grid-cols-2">
          {list.value.items.map((mission) => (
            <li key={mission.id}>
              <Card className="grid h-full content-start justify-items-start gap-3">
                <Chip tone={mission.kind === "team" ? "sun" : "surface"}>{t(mission.kind)}</Chip>
                <h2 className="text-xl font-black">
                  <bdi>{mission.title}</bdi>
                </h2>
                <p className="text-sm text-muted">
                  {t("facts", { difficulty: difficultyLevel(mission.difficulty) ?? 0 })} ·{" "}
                  {t("hoursValue", { hours: mission.estHours })}
                </p>
                {mission.skillIds.length > 0 && (
                  <p className="text-sm text-muted">
                    {mission.skillIds
                      .map((id) => skillName(id))
                      .filter(Boolean)
                      .join(" · ")}
                  </p>
                )}
                <Button size="sm" variant="secondary" asChild>
                  <Link href={`${base}/${mission.id}`}>{t("open")}</Link>
                </Button>
              </Card>
            </li>
          ))}
        </ul>
      )}
      {list.kind === "ok" && list.value.nextCursor && (
        <p className="text-sm text-muted">{t("morePages")}</p>
      )}
    </Frame>
  );
}

export async function MissionDetail({ missionId }: { missionId: string }) {
  const [locale, t, mission] = await Promise.all([
    getLocale(),
    getTranslations("mission"),
    getMission(missionId),
  ]);
  if (mission.kind === "missing") {
    return (
      <Frame>
        <EmptyState title={t("missingMission")} text={t("missingMissionHint")} />
        <Button size="sm" variant="secondary" asChild>
          <Link href={base}>{t("backToCatalogue")}</Link>
        </Button>
      </Frame>
    );
  }
  if (mission.kind !== "ok") {
    return (
      <Frame>
        <Retry
          href={`/${locale}${base}/${missionId}`}
          title={t("readFailed")}
          text={t("readFailedHint")}
          action={t("retry")}
        />
      </Frame>
    );
  }
  const value = mission.value;
  const lookup = await getSkills(value.skillIds);
  return (
    <Frame>
      <Title eyebrow={t(value.kind)} title={value.title} summary={value.brief} />
      <Card className="grid gap-4">
        <h2 className="text-lg font-bold">{t("factsTitle")}</h2>
        <dl className="grid gap-2 text-sm">
          <div className="flex justify-between gap-3">
            <dt className="text-muted">{t("difficulty")}</dt>
            <dd>{t("level", { level: difficultyLevel(value.difficulty) ?? 0 })}</dd>
          </div>
          <div className="flex justify-between gap-3">
            <dt className="text-muted">{t("hours")}</dt>
            <dd>{t("hoursValue", { hours: value.estHours })}</dd>
          </div>
          <div className="flex justify-between gap-3">
            <dt className="text-muted">{t("teamSize")}</dt>
            <dd>
              {value.teamMin === value.teamMax
                ? t("teamSizeExact", { max: value.teamMax })
                : t("teamSizeRange", { min: value.teamMin, max: value.teamMax })}
            </dd>
          </div>
        </dl>
        {value.skillIds.length > 0 && (
          <div className="grid gap-2">
            <h3 className="text-sm font-bold">{t("skills")}</h3>
            <p className="text-sm text-muted">
              {value.skillIds
                .map((id) => {
                  const skill = lookup.matches.get(id);
                  return skill ? localized(skill.name, locale) : null;
                })
                .filter(Boolean)
                .join(" · ") || t("skillsUnknown")}
            </p>
          </div>
        )}
      </Card>
      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("deliverables")}</h2>
        <ul className="grid gap-2">
          {value.deliverables.map((item) => (
            <li key={item.key} className="flex flex-wrap items-center justify-between gap-2 text-sm">
              <bdi>{t(`type_${item.type}`)}</bdi>
              <span className="text-muted">{item.required ? t("required") : t("optional")}</span>
            </li>
          ))}
        </ul>
        {value.deliverables.length === 0 && <p className="text-sm text-muted">{t("noDeliverables")}</p>}
      </Card>
      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("rubric")}</h2>
        <p className="text-sm text-muted">{t("rubricMissing")}</p>
      </Card>
      <Card className="grid gap-3">
        <h2 className="text-lg font-bold">{t("start")}</h2>
        {value.kind === "individual" ? (
          <EnrollButton missionId={value.id} />
        ) : (
          <>
            <CreateTeamForm missionId={value.id} maxMembers={value.teamMax} />
            <p className="text-sm text-muted">{t("teamJoinMissing")}</p>
          </>
        )}
      </Card>
      <Button size="sm" variant="secondary" asChild>
        <Link href={base}>{t("backToCatalogue")}</Link>
      </Button>
    </Frame>
  );
}
