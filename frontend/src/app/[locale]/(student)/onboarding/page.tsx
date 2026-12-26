import { getLocale, getTranslations } from "next-intl/server";
import { redirect } from "next/navigation";
import { OnboardingFlow } from "@/features/onboarding";
import { fetchStudentProfileServer, fetchTracksServer } from "@/shared/api/profile.server";
import { getMe } from "@/shared/auth/server";
import { Card } from "@/shared/ui";

export const instant = false;

export default async function OnboardingPage() {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "onboarding" });
  const me = await getMe();
  if (!me) redirect(`/${locale}/sign-in`);

  const [snapshot, tracks] = await Promise.all([fetchStudentProfileServer(), fetchTracksServer()]);
  if (!snapshot) {
    return (
      <main className="mx-auto w-full max-w-2xl px-4 py-10">
        <Card>
          <p className="nex-error">{t("failed")}</p>
        </Card>
      </main>
    );
  }
  if (snapshot.profile.onboardingDone) redirect(`/${locale}/home`);

  return (
    <main id="main" className="flex-1">
      <OnboardingFlow initial={snapshot} tracks={tracks} locale={locale} />
    </main>
  );
}
