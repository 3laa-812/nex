import { getLocale, getTranslations } from "next-intl/server";
import { EmailPreferencesForm } from "@/features/notifications/preferences-form";
import type { NotificationPreference } from "@/shared/api/notifications";
import { readSession } from "@/shared/api/read.server";
import { RetryState } from "@/shared/ui";

export const instant = false;

export default async function Page() {
  const preferences = await readSession<{ items: NotificationPreference[] }>("/v1/me/notification-preferences");
  if (preferences.kind === "ok") return <EmailPreferencesForm initial={preferences.value.items} />;

  // No form without the saved choices: saving it would overwrite them.
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "notifications" });
  return <RetryState title={t("preferencesErrorTitle")} text={t("errorText")} action={t("retry")} />;
}
