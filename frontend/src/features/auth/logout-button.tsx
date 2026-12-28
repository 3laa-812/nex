"use client";

import { useLocale, useTranslations } from "next-intl";
import { Button } from "@/shared/ui";

export function LogoutButton() {
  const t = useTranslations("auth");
  const locale = useLocale();
  const logout = async () => {
    await fetch("/api/v1/auth/logout", { method: "POST" }).catch(() => undefined);
    // A full load drops every cached page and query of the signed-out user.
    // eslint-disable-next-line @next/next/no-location-assign-relative-destination -- intended
    window.location.assign(`/${locale}/sign-in`);
  };
  return (
    <Button variant="secondary" size="sm" onClick={logout}>
      {t("signOut")}
    </Button>
  );
}
