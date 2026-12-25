"use client";

import { useEffect, useMemo, useState } from "react";
import { useTranslations } from "next-intl";
import { YearPills, toInput, yearChoice, yearPatch, type YearChoice } from "@/entities/student-profile";
import {
  fetchJobRoles,
  localized,
  saveStudentProfile,
  type Goal,
  type JobRole,
  type ProfileSnapshot,
  type StudentProfileInput,
  type Track,
} from "@/shared/api/profile";
import { Button, Card, Field } from "@/shared/ui";

const GOALS: Goal[] = ["internship", "job", "freelance", "graduation_project", "explore"];

type Draft = {
  university: string;
  faculty: string;
  year: YearChoice | null;
  graduationYear: string;
  trackId: string;
  goal: Goal | null;
  roleId: string;
  weeklyHours: string;
  bio: string;
};

/** The profile editor: same fields the onboarding asks, plus the optional ones. */
export function ProfileForm({
  initial,
  tracks,
  locale,
}: {
  initial: ProfileSnapshot;
  tracks: Track[];
  locale: string;
}) {
  const t = useTranslations("profile");
  const g = useTranslations("goal");
  const [etag, setEtag] = useState(initial.etag);
  const [roles, setRoles] = useState<JobRole[]>([]);
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<"idle" | "saved" | "failed" | "conflict">("idle");
  const [draft, setDraft] = useState<Draft>(() => ({
    university: initial.profile.university ?? "",
    faculty: initial.profile.faculty ?? "",
    year: yearChoice(initial.profile),
    graduationYear: initial.profile.graduationYear ? String(initial.profile.graduationYear) : "",
    trackId: initial.profile.trackInterest[0] ?? "",
    goal: initial.profile.goal ?? null,
    roleId: initial.profile.targetRoleId ?? "",
    weeklyHours: initial.profile.weeklyHours ? String(initial.profile.weeklyHours) : "",
    bio: initial.profile.bio ?? "",
  }));

  useEffect(() => {
    // No roles to load for an empty track; the handler clears the list.
    if (!draft.trackId) return;
    let alive = true;
    fetchJobRoles(draft.trackId).then((items) => {
      if (alive) setRoles(items);
    });
    return () => {
      alive = false;
    };
  }, [draft.trackId]);

  const patch = useMemo<Partial<StudentProfileInput>>(
    () => ({
      university: draft.university.trim() || null,
      faculty: draft.faculty.trim() || null,
      ...(draft.year ? yearPatch(draft.year) : {}),
      graduationYear:
        draft.year === "graduated" && draft.graduationYear
          ? Number(draft.graduationYear)
          : draft.year === "graduated"
            ? yearPatch("graduated").graduationYear
            : null,
      trackInterest: draft.trackId ? [draft.trackId] : [],
      goal: draft.goal,
      targetRoleId: draft.roleId || null,
      weeklyHours: draft.weeklyHours ? Number(draft.weeklyHours) : null,
      bio: draft.bio.trim() || null,
    }),
    [draft],
  );

  async function save() {
    setBusy(true);
    setStatus("idle");
    const result = await saveStudentProfile(toInput(initial.profile, patch), etag);
    setBusy(false);
    if (!result.ok) {
      setStatus(result.reason);
      return;
    }
    setEtag(result.snapshot.etag);
    setStatus("saved");
  }

  return (
    <div className="space-y-6">
      <Card>
        <h2 className="text-lg font-semibold">{t("academic")}</h2>
        <div className="mt-4 space-y-4">
          <Field
            label={t("university")}
            name="university"
            placeholder={t("universityPlaceholder")}
            value={draft.university}
            maxLength={120}
            onChange={(e) => setDraft({ ...draft, university: e.target.value })}
          />
          <Field
            label={t("faculty")}
            name="faculty"
            value={draft.faculty}
            maxLength={120}
            onChange={(e) => setDraft({ ...draft, faculty: e.target.value })}
          />
          <div className="space-y-2">
            <span className="text-sm font-bold">{t("studyYear")}</span>
            <YearPills value={draft.year} onChange={(year) => setDraft({ ...draft, year })} />
          </div>
          {draft.year === "graduated" && (
            <Field
              label={t("graduationYear")}
              name="graduationYear"
              type="number"
              ltrData
              min={2000}
              max={2100}
              value={draft.graduationYear}
              onChange={(e) => setDraft({ ...draft, graduationYear: e.target.value })}
            />
          )}
        </div>
      </Card>

      <Card>
        <h2 className="text-lg font-semibold">{t("goals")}</h2>
        <div className="mt-4 space-y-4">
          <label className="nex-field">
            <span>{t("track")}</span>
            <select
              className="nex-input"
              value={draft.trackId}
              onChange={(e) => {
                setRoles([]);
                setDraft({ ...draft, trackId: e.target.value, roleId: "" });
              }}
            >
              <option value="">{t("track")}</option>
              {tracks.map((track) => (
                <option key={track.id} value={track.id}>
                  {localized(track.name, locale)}
                </option>
              ))}
            </select>
          </label>
          <label className="nex-field">
            <span>{t("goal")}</span>
            <select
              className="nex-input"
              value={draft.goal ?? ""}
              onChange={(e) => setDraft({ ...draft, goal: (e.target.value || null) as Goal | null })}
            >
              <option value="">{t("goalPlaceholder")}</option>
              {GOALS.map((goal) => (
                <option key={goal} value={goal}>
                  {g(goal)}
                </option>
              ))}
            </select>
          </label>
          <label className="nex-field">
            <span>{t("targetRole")}</span>
            <select
              className="nex-input"
              value={draft.roleId}
              onChange={(e) => setDraft({ ...draft, roleId: e.target.value })}
            >
              <option value="">{t("rolePlaceholder")}</option>
              {roles.map((role) => (
                <option key={role.id} value={role.id}>
                  {localized(role.name, locale)}
                </option>
              ))}
            </select>
          </label>
          <Field
            label={t("weeklyHours")}
            name="weeklyHours"
            type="number"
            ltrData
            min={1}
            max={80}
            value={draft.weeklyHours}
            onChange={(e) => setDraft({ ...draft, weeklyHours: e.target.value })}
          />
        </div>
      </Card>

      <Card>
        <label className="nex-field">
          <span>{t("bio")}</span>
          <textarea
            className="nex-input"
            dir="auto"
            rows={4}
            maxLength={1000}
            value={draft.bio}
            onChange={(e) => setDraft({ ...draft, bio: e.target.value })}
          />
        </label>
        <p className="nex-help mt-2">{t("bioHelp")}</p>
      </Card>

      <div className="flex items-center gap-3">
        <Button type="button" loading={busy} onClick={save}>
          {t("save")}
        </Button>
        {status === "saved" && (
          <p className="nex-help" role="status">
            {t("saved")}
          </p>
        )}
        {status === "conflict" && (
          <p className="nex-error" role="alert">
            {t("conflict")}
          </p>
        )}
        {status === "failed" && (
          <p className="nex-error" role="alert">
            {t("failed")}
          </p>
        )}
      </div>
    </div>
  );
}
