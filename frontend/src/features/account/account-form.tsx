"use client";

import { useCallback, useState } from "react";
import { useTranslations } from "next-intl";
import { updateMe, type AccountChanges } from "@/shared/api/account";
import { useRouter } from "@/shared/i18n/navigation";
import { useMutation } from "@/shared/lib/use-mutation";
import { Button, Card, ChoiceGroup, Input, Select, WriteError } from "@/shared/ui";
import { accountChanges, type AccountDraft } from "./model";

export function AccountForm({
  initial,
  zones,
  handleLockedUntil,
}: {
  initial: AccountDraft;
  /** Listed on the server, so both renders show the same options. */
  zones: string[];
  /** Already formatted; null when the handle may change now. */
  handleLockedUntil: string | null;
}) {
  const t = useTranslations("account");
  const router = useRouter();
  const [saved, setSaved] = useState(initial);
  const [draft, setDraft] = useState(initial);
  const [done, setDone] = useState(false);
  const { run, pending, failure, code } = useMutation(
    useCallback((changes: AccountChanges) => updateMe(changes), []),
  );
  const changes = accountChanges(saved, draft);

  function edit(patch: Partial<AccountDraft>) {
    setDone(false);
    setDraft({ ...draft, ...patch });
  }

  async function save() {
    if (!changes) return;
    const result = await run(changes);
    if (!result?.ok) return;
    const next = {
      ...draft,
      displayName: draft.displayName.trim(),
      handle: draft.handle.trim().toLowerCase(),
    };
    setSaved(next);
    setDraft(next);
    setDone(true);
    // The shell shows the name, and it is rendered on the server.
    router.refresh();
  }

  return (
    <Card>
      <form
        className="grid gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          void save();
        }}
      >
        <Input
          label={t("name")}
          name="displayName"
          required
          maxLength={80}
          autoComplete="name"
          value={draft.displayName}
          onChange={(event) => edit({ displayName: event.target.value })}
        />
        <Input
          label={t("handle")}
          name="handle"
          ltrData
          minLength={3}
          maxLength={30}
          pattern="[A-Za-z0-9\-]+"
          autoCapitalize="none"
          spellCheck={false}
          disabled={handleLockedUntil !== null}
          help={handleLockedUntil ? t("handleLocked", { date: handleLockedUntil }) : t("handleHelp")}
          value={draft.handle}
          onChange={(event) => edit({ handle: event.target.value })}
        />
        <Select
          label={t("timezone")}
          help={t("timezoneHelp")}
          value={draft.timezone}
          onChange={(event) => edit({ timezone: event.target.value })}
          options={zones.map((zone) => ({ value: zone, label: zone.replaceAll("_", " ") }))}
        />
        <ChoiceGroup
          legend={t("language")}
          value={draft.locale}
          onChange={(locale) => edit({ locale })}
          options={[
            { value: "ar", label: "العربية" },
            { value: "en", label: "English" },
          ]}
        />
        <div className="grid justify-items-start gap-2">
          <Button type="submit" loading={pending} disabled={!changes}>
            {t("save")}
          </Button>
          {done && (
            <p className="nex-help" role="status">
              {t("saved")}
            </p>
          )}
          <WriteError failure={failure} code={code} />
        </div>
      </form>
    </Card>
  );
}
