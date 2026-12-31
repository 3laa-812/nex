"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import {
  Avatar,
  Banner,
  Button,
  Checkbox,
  Chip,
  ConfidenceStars,
  EmptyState,
  ErrorState,
  Heading,
  Icon,
  IconButton,
  List,
  ListItem,
  LoopSteps,
  MentorRow,
  MissionCard,
  MultiChoiceGroup,
  Note,
  PasswordInput,
  ProofStack,
  RadioCards,
  SideNav,
  SkillCard,
  Skeleton,
  Staircase,
  Switch,
  TabBar,
  Table,
  ToastProvider,
  useToast,
  VerifiedCoin,
  type Confidence,
  type IconName,
  type NavItem,
} from "@/shared/ui";

const ICON_NAMES: IconName[] = [
  "arrow",
  "handArrow",
  "chevron",
  "back",
  "send",
  "external",
  "search",
  "check",
  "plus",
  "close",
  "play",
  "clock",
  "warning",
  "info",
  "star",
  "calendar",
  "heart",
  "bell",
  "settings",
  "user",
  "lock",
  "eye",
  "eyeOff",
  "trash",
  "download",
  "upload",
  "home",
];

function ToastButton() {
  const t = useTranslations("ds");
  const toast = useToast();
  return (
    <Button
      size="sm"
      variant="secondary"
      className="self-start"
      onClick={() => toast({ tone: "success", message: t("saved") })}
    >
      {t("showToast")}
    </Button>
  );
}

/** The interactive half of the design-system page. */
export function Gallery() {
  const t = useTranslations("ds");
  const s = useTranslations("status");
  const [level, setLevel] = useState<Confidence>(2);
  const [step, setStep] = useState(0);
  const [booked, setBooked] = useState(false);

  const home: NavItem = { href: "/design-system", label: t("navHome"), icon: "home" };
  const missions: NavItem = { href: "/", label: t("navMissions"), icon: "check" };
  const proof: NavItem = { href: "/sign-in", label: t("navProof"), icon: "star" };
  const mentors: NavItem = {
    href: "/verify-email",
    label: t("navMentors"),
    icon: "user",
  };
  const options = [
    { value: "a", label: t("optionA") },
    { value: "b", label: t("optionB") },
    { value: "c", label: t("optionC") },
  ];

  return (
    <ToastProvider closeLabel={t("close")}>
      <section className="flex flex-col gap-4">
        <Heading level={2}>{t("icons")}</Heading>
        <ul className="m-0 flex list-none flex-wrap gap-4 p-0 text-2xl">
          {ICON_NAMES.map((name) => (
            <li key={name} className="flex flex-col items-center gap-1">
              <Icon name={name} />
              <code className="text-2xs">{name}</code>
            </li>
          ))}
        </ul>
        <div className="flex gap-2">
          <IconButton icon="bell" label={t("navMentors")} />
          <IconButton icon="close" label={t("close")} />
        </div>
      </section>

      <section className="flex max-w-xl flex-col gap-4">
        <Heading level={2}>{t("forms")}</Heading>
        <PasswordInput
          label={t("password")}
          showLabel={t("showPassword")}
          hideLabel={t("hidePassword")}
        />
        <MultiChoiceGroup
          legend={t("multi")}
          max={2}
          options={options}
          defaultValue={["a"]}
        />
        <RadioCards
          legend={t("radioCards")}
          defaultValue="a"
          options={options.map((o) => ({ ...o, description: t("optionHelp") }))}
        />
        <Checkbox label={t("checkbox")} defaultChecked />
        <Switch label={t("switch")} />
      </section>

      <section className="flex flex-col gap-4">
        <Heading level={2}>{t("display")}</Heading>
        <div className="flex flex-wrap items-center gap-3">
          {(["surface", "sun", "pink", "ink", "success", "danger"] as const).map(
            (tone) => (
              <Chip key={tone} tone={tone}>
                {tone}
              </Chip>
            ),
          )}
          <Avatar name={t("person")} />
          <Avatar name={t("person")} tone="sun" size="lg" />
        </div>
        <List>
          <ListItem
            title={t("missionTitle")}
            meta={t("missionMeta")}
            leading={<Avatar name={t("person")} />}
            trailing={<Chip tone="ink">{s("verified")}</Chip>}
          />
          <ListItem title={t("skillTitle")} meta={t("skillBody")} />
        </List>
        <Table
          caption={t("tableCaption")}
          columns={[t("tableAbout"), t("tableInApp"), t("tableEmail")]}
          rows={[
            {
              id: "reviews",
              cells: [
                t("navProof"),
                <Checkbox key="a" label={t("tableInApp")} defaultChecked />,
                <Checkbox key="e" label={t("tableEmail")} />,
              ],
            },
          ]}
        />
        <Note>{t("noteText")}</Note>
        <ConfidenceStars level={level} label={t("confidence")} onChange={setLevel} />
      </section>

      <section className="flex flex-col gap-4">
        <Heading level={2}>{t("feedback")}</Heading>
        {(["info", "success", "warning", "danger"] as const).map((tone) => (
          <Banner key={tone} tone={tone}>
            {t("bannerText")}
          </Banner>
        ))}
        <ToastButton />
        <Skeleton label={t("loading")} />
        <EmptyState
          title={t("emptyTitle")}
          text={t("emptyText")}
          action={<Button size="sm">{t("primary")}</Button>}
        />
        <ErrorState
          title={t("errorTitle")}
          text={t("errorText")}
          action={
            <Button size="sm" variant="secondary">
              {t("retry")}
            </Button>
          }
        />
      </section>

      <section className="flex flex-col gap-4">
        <Heading level={2}>{t("navigation")}</Heading>
        <SideNav
          label={t("navigation")}
          current={home.href}
          groups={[
            { items: [home] },
            { title: t("navGroup"), items: [missions, proof, mentors] },
          ]}
        />
        <TabBar
          label={t("navigation")}
          current={home.href}
          items={[home, missions, proof, mentors]}
        />
      </section>

      <section className="flex flex-col gap-8">
        <Heading level={2}>{t("pieces")}</Heading>
        <Staircase total={6} done={2} active label={t("stairLabel")} />
        <LoopSteps
          label={t("pieces")}
          selected={step}
          onSelect={setStep}
          steps={[
            { label: t("loop1"), caption: t("optionHelp") },
            { label: t("loop2"), caption: t("optionHelp") },
            { label: t("loop3"), caption: t("optionHelp") },
            { label: t("loop4"), caption: t("optionHelp") },
          ]}
        />
        <div className="grid gap-8 md:grid-cols-2">
          <SkillCard
            title={t("skillTitle")}
            level={3}
            levelLabel={t("confidence")}
            processLabel={t("processVerified")}
            summary={t("skillBody")}
            evidenceTitle={t("evidence")}
            evidence={[{ title: t("missionTitle"), meta: t("missionMeta") }]}
            showLabel={t("showEvidence")}
            backLabel={t("flipBack")}
          />
          <MissionCard
            title={t("missionTitle")}
            brief={t("missionMeta")}
            status="in_progress"
            statusLabel={s("in_progress")}
            action={<Button size="sm">{t("primary")}</Button>}
          />
        </div>
        <div className="flex flex-wrap items-center gap-8">
          <VerifiedCoin label={s("verified")} />
          <ProofStack earned={4} label={t("stairLabel")} />
        </div>
        <MentorRow
          name={t("person")}
          role={t("mentorRole")}
          session={t("missionMeta")}
          action={
            <Button variant="secondary" size="sm" aria-pressed={booked} onClick={() => setBooked(!booked)}>
              {booked && <Icon name="check" />}
              {booked ? t("booked") : t("primary")}
            </Button>
          }
        />
      </section>
    </ToastProvider>
  );
}
