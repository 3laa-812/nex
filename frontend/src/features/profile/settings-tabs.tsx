"use client";

import { useTranslations } from "next-intl";
import { Link, usePathname } from "@/shared/i18n/navigation";

const TABS = [
  { href: "/settings/profile", key: "profile" },
  { href: "/settings/account", key: "account" },
  { href: "/settings/notifications", key: "notifications" },
] as const;

export function SettingsTabs() {
  const t = useTranslations("settings");
  const pathname = usePathname();
  return (
    <nav className="nex-seg" aria-label={t("title")}>
      {TABS.map((tab) => (
        <Link key={tab.href} href={tab.href} aria-current={pathname === tab.href ? "page" : undefined}>
          {t(`tabs.${tab.key}`)}
        </Link>
      ))}
    </nav>
  );
}
