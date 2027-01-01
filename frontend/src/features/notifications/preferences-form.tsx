"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { putNotificationPreferences, type NotificationPreference } from "@/shared/api/notifications";
import { useMutation } from "@/shared/lib/use-mutation";
import { Banner, Button, Card, Switch, WriteError } from "@/shared/ui";
import { notificationKind } from "./model";
import { EMAIL_TYPES, emailChoices, toPreferences, type EmailChoices } from "./preferences";

/**
 * The API can save preferences but not return them, so the form starts at the
 * standard setup and says so. After a save it shows what the server stored.
 */
export function EmailPreferencesForm() {
  const t = useTranslations("notifications");
  const [choices, setChoices] = useState<EmailChoices>(() => emailChoices([]));
  const [saved, setSaved] = useState(false);
  const { run, pending, failure, code } = useMutation(
    useCallback((items: NotificationPreference[]) => putNotificationPreferences(items), []),
  );

  function change(next: EmailChoices) {
    setSaved(false);
    setChoices(next);
  }

  async function save() {
    const result = await run(toPreferences(choices));
    if (!result?.ok) return;
    setChoices(emailChoices(result.value.items));
    setSaved(true);
  }

  return (
    <Card>
      <form
        className="grid justify-items-start gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          void save();
        }}
      >
        <h2 className="m-0 text-lg font-bold">{t("emailTitle")}</h2>
        <p className="m-0 text-muted">{t("inboxAlways")}</p>
        {!saved && <Banner>{t("unknownSaved")}</Banner>}
        <div className="grid gap-1">
          {EMAIL_TYPES.map((type) => (
            <Switch
              key={type}
              label={t(`kind.${notificationKind(type)}`)}
              checked={choices[type]}
              onChange={(event) => change({ ...choices, [type]: event.target.checked })}
            />
          ))}
        </div>
        <div className="flex flex-wrap gap-3">
          <Button type="submit" loading={pending}>
            {t("save")}
          </Button>
          <Button
            variant="text"
            onClick={() => change(emailChoices(EMAIL_TYPES.map((type) => ({ type, channel: "email", enabled: false }))))}
          >
            {t("allOff")}
          </Button>
        </div>
        {saved && (
          <p className="nex-help" role="status">
            {t("saved")}
          </p>
        )}
        <WriteError failure={failure} code={code} />
      </form>
    </Card>
  );
}
