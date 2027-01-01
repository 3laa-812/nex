import { getLocale, getTranslations } from "next-intl/server";
import { AccountActions } from "@/features/account/account-actions";
import { AccountForm } from "@/features/account/account-form";
import { getMe } from "@/shared/auth/server";
import { formatDayTime, safeZone } from "@/shared/lib/timezone";
import { Card } from "@/shared/ui";

export const instant = false;

export default async function AccountSettingsPage() {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "settings" });
  const me = await getMe();
  if (!me) return null;
  const timezone = safeZone(me.timezone);
  return (
    <>
      <p className="m-0 text-sm text-muted">
        <bdi dir="ltr">{me.email}</bdi>
      </p>
      <AccountForm
        initial={{
          displayName: me.displayName,
          handle: me.handle ?? "",
          timezone,
          locale: me.locale,
        }}
        zones={[...new Set([timezone, ...Intl.supportedValuesOf("timeZone")])]}
        handleLockedUntil={
          me.handleChangeableAt ? formatDayTime(me.handleChangeableAt, locale, timezone) : null
        }
      />
      <Card>
        <h2 className="text-lg font-bold">{t("privacy")}</h2>
        <AccountActions />
      </Card>
    </>
  );
}
