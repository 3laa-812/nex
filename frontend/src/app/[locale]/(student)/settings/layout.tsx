import { getTranslations } from "next-intl/server";
import { getLocale } from "next-intl/server";
import { SettingsTabs } from "@/features/profile";
import { Heading } from "@/shared/ui";

export const instant = false;

export default async function SettingsLayout({ children }: { children: React.ReactNode }) {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "settings" });
  return (
    <main id="main" className="mx-auto w-full max-w-3xl flex-1 space-y-6 px-4 py-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <Heading>{t("title")}</Heading>
        <SettingsTabs />
      </div>
      {children}
    </main>
  );
}
