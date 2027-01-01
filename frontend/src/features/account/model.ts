import type { AccountChanges } from "@/shared/api/account";

export type AccountDraft = {
  displayName: string;
  handle: string;
  timezone: string;
  locale: "ar" | "en";
};

/** Only what differs: PATCH keeps absent fields, and a handle change is rationed. */
export function accountChanges(saved: AccountDraft, draft: AccountDraft): AccountChanges | null {
  const next = {
    displayName: draft.displayName.trim(),
    handle: draft.handle.trim().toLowerCase(),
    timezone: draft.timezone,
    locale: draft.locale,
  };
  const changes: AccountChanges = {};
  if (next.displayName && next.displayName !== saved.displayName) changes.displayName = next.displayName;
  if (next.handle && next.handle !== saved.handle) changes.handle = next.handle;
  if (next.timezone !== saved.timezone) changes.timezone = next.timezone;
  if (next.locale !== saved.locale) changes.locale = next.locale;
  return Object.keys(changes).length ? changes : null;
}
