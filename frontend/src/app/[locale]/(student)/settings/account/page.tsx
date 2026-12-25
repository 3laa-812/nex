import { getLocale, getTranslations } from "next-intl/server";
import { AccountActions } from "@/features/account/account-actions";
import { getMe } from "@/shared/auth/server";
import { Card } from "@/shared/ui";

export const instant = false;

export default async function AccountSettingsPage() {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "settings" });
  const me = await getMe();
  if (!me) return null;
  return (
    <>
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
    </>
  );
}
