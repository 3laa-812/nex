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
import { useRouter } from "@/shared/i18n/navigation";
import { Button, Card, Field } from "@/shared/ui";

const STEPS = 3;

type Draft = {
  university: string;
  faculty: string;
  year: YearChoice | null;
  trackId: string;
  goal: Goal | null;
  roleId: string;
};

/**
 * The three onboarding questions from the team's Figma frame: where the
 * student is now, their track, then their goal and target role. Every answer
 * is saved before the next question opens, so a refresh resumes in place.
 */
export function OnboardingFlow({
  initial,
  tracks,
  locale,
}: {
  initial: ProfileSnapshot;
  tracks: Track[];
  locale: string;
}) {
  const t = useTranslations("onboarding");
  const g = useTranslations("goal");
  const router = useRouter();
  const [etag, setEtag] = useState(initial.etag);
  const [step, setStep] = useState(1);
  const [roles, setRoles] = useState<JobRole[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [draft, setDraft] = useState<Draft>(() => ({
    university: initial.profile.university ?? "",
    faculty: initial.profile.faculty ?? "",
    year: yearChoice(initial.profile),
    trackId: initial.profile.trackInterest[0] ?? "",
    goal: initial.profile.goal ?? null,
    roleId: initial.profile.targetRoleId ?? "",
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
      trackInterest: draft.trackId ? [draft.trackId] : [],
      goal: draft.goal,
      targetRoleId: draft.roleId || null,
    }),
    [draft],
  );

  async function persist(done = false): Promise<boolean> {
    setBusy(true);
    setError("");
    const result = await saveStudentProfile(
      toInput(initial.profile, { ...patch, onboardingDone: done || initial.profile.onboardingDone }),
      etag,
    );
    setBusy(false);
    if (!result.ok) {
      setError(t("failed"));
      return false;
    }
    setEtag(result.snapshot.etag);
    return true;
  }

  async function next() {
    if (step === 1 && !draft.year) return setError(t("chooseOne"));
    if (step === 2 && !draft.trackId) return setError(t("chooseOne"));
    if (step < STEPS) {
      if (await persist()) setStep(step + 1);
      return;
    }
    if (await persist(true)) {
      // The student group reads cookies on every request (instant = false), so
      // the push alone renders the dashboard with the finished profile. A
      // refresh() here cancels the push that is still in flight.
      router.push("/home");
    }
  }

  const goals: Goal[] = ["internship", "job", "freelance", "graduation_project", "explore"];

  return (
    <div className="mx-auto w-full max-w-2xl space-y-6 px-4 py-10">
      <ol className="flex gap-3" aria-label={t("progress", { current: step, total: STEPS })}>
        {Array.from({ length: STEPS }, (_, i) => (
          <li
            key={i}
            aria-current={i + 1 === step ? "step" : undefined}
            className={`h-3 flex-1 rounded-pill border-[length:var(--nex-border)] border-line ${
              i + 1 <= step ? "bg-sun" : "bg-transparent"
            }`}
          />
        ))}
      </ol>

      <Card>
        <p className="nex-hand text-accent-text">{t("progress", { current: step, total: STEPS })}</p>

        {step === 1 && (
          <section className="mt-2 space-y-5">
            <h1 className="text-2xl font-extrabold">{t("step1Title")}</h1>
            <p className="text-muted">{t("step1Lead")}</p>
            <div className="space-y-2">
              <span className="text-sm font-bold">{t("year")}</span>
              <YearPills value={draft.year} onChange={(year) => setDraft({ ...draft, year })} />
            </div>
            <Field
              label={t("faculty")}
              name="faculty"
              placeholder={t("facultyPlaceholder")}
              value={draft.faculty}
              maxLength={120}
              onChange={(e) => setDraft({ ...draft, faculty: e.target.value })}
            />
          </section>
        )}

        {step === 2 && (
          <section className="mt-2 space-y-5">
            <h1 className="text-2xl font-extrabold">{t("step2Title")}</h1>
            <p className="text-muted">{t("step2Lead")}</p>
            {tracks.length === 0 ? (
              <p className="nex-help">{t("emptyTracks")}</p>
            ) : (
              <div role="group" className="flex flex-wrap gap-2">
                {tracks.map((track) => {
                  const on = draft.trackId === track.id;
                  return (
                    <button
                      key={track.id}
                      type="button"
                      aria-pressed={on}
                      onClick={() => {
                        setRoles([]);
                        setDraft({ ...draft, trackId: track.id, roleId: "" });
                      }}
                      className={`min-h-11 rounded-pill border-[length:var(--nex-border)] px-4 text-sm font-bold ${
                        on ? "border-ink bg-ink text-on-ink" : "border-line bg-surface text-text"
                      }`}
                    >
                      {localized(track.name, locale)}
                    </button>
                  );
                })}
              </div>
            )}
          </section>
        )}

        {step === 3 && (
          <section className="mt-2 space-y-5">
            <h1 className="text-2xl font-extrabold">{t("step3Title")}</h1>
            <p className="text-muted">{t("step3Lead")}</p>
            <label className="nex-field">
              <span>{t("goal")}</span>
              <select
                className="nex-input"
                value={draft.goal ?? ""}
                onChange={(e) => setDraft({ ...draft, goal: (e.target.value || null) as Goal | null })}
              >
                <option value="">{t("goalPlaceholder")}</option>
                {goals.map((goal) => (
                  <option key={goal} value={goal}>
                    {g(goal)}
                  </option>
                ))}
              </select>
            </label>
            <label className="nex-field">
              <span>{t("role")}</span>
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
            {roles.length === 0 && <p className="nex-help">{t("emptyRoles")}</p>}
          </section>
        )}

        {error && (
          <p className="nex-error mt-4" role="alert">
            {error}
          </p>
        )}

        <div className="mt-8 flex items-center justify-between gap-3">
          <Button
            type="button"
            variant="secondary"
            size="sm"
            disabled={step === 1 || busy}
            onClick={() => setStep(Math.max(1, step - 1))}
          >
            {t("back")}
          </Button>
          <Button type="button" size="sm" loading={busy} onClick={next}>
            {step === STEPS ? t("finish") : t("next")}
          </Button>
        </div>
      </Card>
    </div>
  );
}
