import type { StudentProfile, StudentProfileInput } from "@/shared/api/profile";

export const YEAR_MAX = 7;

/** The five answers the design shows for "Where are you now?". */
export const YEAR_CHOICES = ["1", "2", "3", "4plus", "graduated"] as const;
export type YearChoice = (typeof YEAR_CHOICES)[number];

export function currentYear(now: Date = new Date()): number {
  return now.getFullYear();
}

/** The pill a stored profile corresponds to, or null when nothing is set. */
export function yearChoice(
  profile: Pick<StudentProfile, "studyYear" | "graduationYear">,
): YearChoice | null {
  if (profile.studyYear) {
    if (profile.studyYear >= 4) return "4plus";
    return String(profile.studyYear) as YearChoice;
  }
  return profile.graduationYear ? "graduated" : null;
}

/**
 * The stored fields for a pill. "Graduated" has no study year, so it keeps the
 * calendar year of graduation and the profile editor can correct it.
 */
export function yearPatch(
  choice: YearChoice,
  now: Date = new Date(),
): Pick<StudentProfileInput, "studyYear" | "graduationYear"> {
  switch (choice) {
    case "1":
      return { studyYear: 1, graduationYear: null };
    case "2":
      return { studyYear: 2, graduationYear: null };
    case "3":
      return { studyYear: 3, graduationYear: null };
    case "4plus":
      return { studyYear: 4, graduationYear: null };
    case "graduated":
      return { studyYear: null, graduationYear: currentYear(now) };
  }
}

/**
 * A full replacement body. The API PUT replaces every field, so anything the
 * form does not show (links, university) is carried over from what was read
 * instead of being silently cleared.
 */
export function toInput(
  profile: StudentProfile,
  patch: Partial<StudentProfileInput> = {},
): StudentProfileInput {
  return {
    university: profile.university ?? null,
    faculty: profile.faculty ?? null,
    studyYear: profile.studyYear ?? null,
    graduationYear: profile.graduationYear ?? null,
    goal: profile.goal ?? null,
    targetRoleId: profile.targetRoleId ?? null,
    weeklyHours: profile.weeklyHours ?? null,
    bio: profile.bio ?? null,
    links: profile.links,
    trackInterest: profile.trackInterest,
    onboardingDone: profile.onboardingDone,
    ...patch,
  };
}

/** The minimum the product needs before onboarding counts as finished. */
export function isComplete(
  profile: Pick<StudentProfile, "faculty" | "goal" | "trackInterest">,
): boolean {
  return Boolean(profile.faculty && profile.goal && profile.trackInterest.length > 0);
}
