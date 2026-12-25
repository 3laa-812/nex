import { getLocale, getTranslations } from "next-intl/server";
import { redirect } from "next/navigation";
import { ProfileForm } from "@/features/profile";
import { fetchStudentProfileServer, fetchTracksServer } from "@/shared/api/profile.server";
import { getMe } from "@/shared/auth/server";
import { Card } from "@/shared/ui";

export const instant = false;

export default async function ProfileSettingsPage() {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "profile" });
  const me = await getMe();
  if (!me) redirect(`/${locale}/sign-in`);

  const [snapshot, tracks] = await Promise.all([fetchStudentProfileServer(), fetchTracksServer()]);
  if (!snapshot) {
    return (
      <Card>
        <p className="nex-error">{t("failed")}</p>
      </Card>
    );
  }
  return (
    <>
      <p className="text-muted">{t("subtitle")}</p>
      <ProfileForm initial={snapshot} tracks={tracks} locale={locale} />
    </>
  );
}
