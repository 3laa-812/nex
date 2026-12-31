import { getLocale, getTranslations } from "next-intl/server";
import { getSkills, getTracks } from "@/shared/api/catalogue.server";
import { Link } from "@/shared/i18n/navigation";
import { localized } from "@/shared/lib/localized";
import {
  Button,
  Card,
  Chip,
  EmptyState,
  FilterChips,
  MissionCard,
  PageHeader,
  PageShell,
  RetryState,
} from "@/shared/ui";
import { CreateTeamForm, EnrollButton } from "./actions";
import { getMission, listMissions } from "./data.server";
import { difficultyLevel, type MissionFilters } from "./model";
import { SubmissionForm } from "./workspace";

const base = "/missions";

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
  const skillName = (id: string) => localized(skills.matches.get(id)?.name, locale);
  const active = filters.trackId ?? null;
  return (
    <PageShell>
      <PageHeader eyebrow={t("practice")} title={t("catalogue")} summary={t("catalogueIntro")} />
      {tracks.kind === "ok" && tracks.value.items.length > 0 && (
        <FilterChips
          label={t("filters")}
          items={[
            { href: base, label: t("allTracks"), current: !active },
            ...tracks.value.items.map((track) => ({
              href: `${base}?trackId=${track.id}`,
              label: localized(track.name, locale),
              current: active === track.id,
            })),
          ]}
        />
      )}
      {list.kind !== "ok" ? (
        <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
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
            <li key={mission.id} className="grid">
              <MissionCard
                eyebrow={t(mission.kind)}
                title={mission.title}
                brief={[
                  t("facts", { difficulty: difficultyLevel(mission.difficulty) ?? 0 }),
                  t("hoursValue", { hours: mission.estHours }),
                  ...mission.skillIds.map(skillName).filter(Boolean),
                ].join(" · ")}
                status="open"
                statusLabel={t("statusOpen")}
                action={
                  <Button size="sm" asChild>
                    <Link href={`${base}/${mission.id}`}>{t("open")}</Link>
                  </Button>
                }
              />
            </li>
          ))}
        </ul>
      )}
      {list.kind === "ok" && list.value.nextCursor && (
        <p className="text-sm text-muted">{t("morePages")}</p>
      )}
    </PageShell>
  );
}

async function MissionUnavailable({ failed }: { failed: boolean }) {
  const t = await getTranslations("mission");
  return (
    <PageShell narrow>
      {failed ? (
        <RetryState title={t("readFailed")} text={t("readFailedHint")} action={t("retry")} />
      ) : (
        <EmptyState
          title={t("missingMission")}
          text={t("missingMissionHint")}
          action={
            <Button size="sm" variant="secondary" asChild>
              <Link href={base}>{t("backToCatalogue")}</Link>
            </Button>
          }
        />
      )}
    </PageShell>
  );
}

export async function MissionDetail({ missionId }: { missionId: string }) {
  const [locale, t, mission] = await Promise.all([
    getLocale(),
    getTranslations("mission"),
    getMission(missionId),
  ]);
  if (mission.kind !== "ok") return <MissionUnavailable failed={mission.kind !== "missing"} />;
  const value = mission.value;
  const lookup = await getSkills(value.skillIds);
  const skillNames = value.skillIds
    .map((id) => localized(lookup.matches.get(id)?.name, locale))
    .filter(Boolean);
  const facts = [
    [t("difficulty"), t("level", { level: difficultyLevel(value.difficulty) ?? 0 })],
    [t("hours"), t("hoursValue", { hours: value.estHours })],
    [
      t("teamSize"),
      value.teamMin === value.teamMax
        ? t("teamSizeExact", { max: value.teamMax })
        : t("teamSizeRange", { min: value.teamMin, max: value.teamMax }),
    ],
  ];
  return (
    <PageShell narrow>
      <PageHeader eyebrow={t(value.kind)} title={value.title} summary={value.brief} />
      <Card className="grid gap-4">
        <h2 className="m-0 text-lg font-bold">{t("factsTitle")}</h2>
        <dl className="grid gap-2 text-sm">
          {facts.map(([term, detail]) => (
            <div key={term} className="flex justify-between gap-3">
              <dt className="text-muted">{term}</dt>
              <dd>{detail}</dd>
            </div>
          ))}
        </dl>
        {skillNames.length > 0 && (
          <div className="flex flex-wrap gap-2" aria-label={t("skills")}>
            {skillNames.map((name) => (
              <Chip key={name}>{name}</Chip>
            ))}
          </div>
        )}
      </Card>
      <Card className="grid gap-3">
        <h2 className="m-0 text-lg font-bold">{t("deliverables")}</h2>
        {value.deliverables.length === 0 ? (
          <p className="text-sm text-muted">{t("noDeliverables")}</p>
        ) : (
          <ul className="grid gap-2">
            {value.deliverables.map((item) => (
              <li key={item.key} className="flex flex-wrap items-center justify-between gap-2 text-sm">
                <bdi>{t(`type_${item.type}`)}</bdi>
                <span className="text-muted">{item.required ? t("required") : t("optional")}</span>
              </li>
            ))}
          </ul>
        )}
      </Card>
      <Card className="grid justify-items-start gap-3">
        <h2 className="m-0 text-lg font-bold">{t("start")}</h2>
        {value.kind === "individual" ? (
          <EnrollButton missionId={value.id} />
        ) : (
          <CreateTeamForm missionId={value.id} maxMembers={value.teamMax} />
        )}
        <Button size="sm" variant="text" asChild>
          <Link href={`${base}/${value.id}/submit`}>{t("alreadyStarted")}</Link>
        </Button>
      </Card>
      <Button size="sm" variant="secondary" asChild className="justify-self-start">
        <Link href={base}>{t("backToCatalogue")}</Link>
      </Button>
    </PageShell>
  );
}

/** Hand in the work for a mission the student has already started. */
export async function MissionWorkspace({ missionId }: { missionId: string }) {
  const [t, mission] = await Promise.all([getTranslations("mission"), getMission(missionId)]);
  if (mission.kind !== "ok") return <MissionUnavailable failed={mission.kind !== "missing"} />;
  const value = mission.value;
  return (
    <PageShell narrow>
      <PageHeader eyebrow={t("workspaceEyebrow")} title={value.title} summary={t("workspaceIntro")} />
      <SubmissionForm missionId={value.id} deliverables={value.deliverables} />
      <Button size="sm" variant="text" asChild className="justify-self-start">
        <Link href={`${base}/${value.id}`}>{t("backToMission")}</Link>
      </Button>
    </PageShell>
  );
}
