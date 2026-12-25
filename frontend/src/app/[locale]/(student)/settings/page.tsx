import { getLocale, getTranslations } from "next-intl/server";
import { AccountActions } from "@/features/account/account-actions";
import { Link } from "@/shared/i18n/navigation";
import { getMe } from "@/shared/auth/server";
import { Card } from "@/shared/ui";

export const instant = false;

export default async function SettingsPage() {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "settings" });
  const home = await getTranslations({ locale, namespace: "home" });
  const me = await getMe();
  if (!me) return null;
  return (
    <main className="mx-auto w-full max-w-3xl flex-1 space-y-6 px-4 py-8">
      <div className="flex items-center justify-between gap-3">
        <h1 className="text-2xl font-bold">{t("title")}</h1>
        <Link href="/home" className="text-sm underline">
          {home("settings")}
        </Link>
      </div>
      <Card>
        <h2 className="text-lg font-semibold">{t("account")}</h2>
        <p className="text-sm">{me.displayName}</p>
        <p className="text-sm text-muted" dir="ltr">
          {me.email}
        </p>
      </Card>
      <Card>
        <h2 className="text-lg font-semibold">{t("privacy")}</h2>
        <AccountActions />
      </Card>
    </main>
  );
}
