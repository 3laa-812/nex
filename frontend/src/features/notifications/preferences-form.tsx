"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { putNotificationPreferences, type NotificationPreference } from "@/shared/api/notifications";
import { useMutation } from "@/shared/lib/use-mutation";
import { Button, Card, Switch, WriteError } from "@/shared/ui";
import { notificationKind } from "./model";
import { EMAIL_TYPES, emailChoices, toPreferences, type EmailChoices } from "./preferences";

export function EmailPreferencesForm({ initial }: { initial: NotificationPreference[] }) {
  const t = useTranslations("notifications");
  const [stored, setStored] = useState(initial);
  const [choices, setChoices] = useState<EmailChoices>(() => emailChoices(initial));
  const [saved, setSaved] = useState(false);
  const { run, pending, failure, code } = useMutation(
    useCallback((items: NotificationPreference[]) => putNotificationPreferences(items), []),
  );

  function change(next: EmailChoices) {
    setSaved(false);
    setChoices(next);
  }

  async function save() {
    const result = await run(toPreferences(choices, stored));
    if (!result?.ok) return;
    setStored(result.value.items);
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
