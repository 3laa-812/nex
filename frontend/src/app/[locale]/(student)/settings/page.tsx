import { getLocale } from "next-intl/server";
import { redirect } from "next/navigation";

export const instant = false;

// The settings root has no content of its own; the profile tab is the landing.
export default async function SettingsIndexPage() {
  const locale = await getLocale();
  redirect(`/${locale}/settings/profile`);
}
