"use client";

import { useTranslations } from "next-intl";
import { useRouter } from "@/shared/i18n/navigation";
import { Button } from "@/shared/ui";

export function LogoutButton() {
  const t = useTranslations("auth");
  const router = useRouter();
  const logout = async () => {
    await fetch("/api/v1/auth/logout", { method: "POST" }).catch(() => undefined);
    router.replace("/sign-in");
    router.refresh();
  };
  return (
    <Button variant="secondary" size="sm" onClick={logout}>
      {t("signOut")}
    </Button>
  );
}
