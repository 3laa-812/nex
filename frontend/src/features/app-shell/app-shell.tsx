import type { ReactNode } from "react";
import { getTranslations } from "next-intl/server";
import { LogoutButton } from "@/features/auth/logout-button";
import { NotificationBell } from "@/features/notifications/bell";
import type { Me } from "@/shared/auth/server";
import { LocaleSwitch } from "@/shared/i18n/locale-switch";
import { Link } from "@/shared/i18n/navigation";
import { AccountPanel, AccountTrigger, Logo } from "@/shared/ui";
import { ThemeSwitch } from "@/shared/ui/theme";
import { AppSideNav, AppTabBar, type AppNavItem } from "./app-nav";
import { destinationsFor, dockDestinations, type Destination } from "./destinations";

/** Sidebar from 768px up, top bar and bottom tabs below it (DESIGN.md §8). */
export async function AppShell({
  locale,
  me,
  children,
}: {
  locale: string;
  me: Me;
  children: ReactNode;
}) {
  const t = await getTranslations({ locale, namespace: "shell" });
  const groups = destinationsFor(me.roles);
  const { main, practice, areas, account } = groups;
  const toItem = ({ key, ...destination }: Destination): AppNavItem => ({
    ...destination,
    label: t(key),
  });
  const name = me.displayName.trim() || me.email;
  // Unique per language: after a switch Next keeps the previous tree hidden in
  // the DOM, and popoverTarget would otherwise open that hidden copy.
  const panelId = `account-panel-${locale}`;
  const phone = dockDestinations(groups);

  const logo = (
    <Link href="/home" aria-label={t("homeLink")} className="no-underline">
      <Logo />
    </Link>
  );

  return (
    <div className="nex-shell">
      <header className="nex-shell-top">
        {logo}
        <div className="flex items-center gap-3">
          <NotificationBell />
          <AccountTrigger panelId={panelId} label={t("account")} name={name} compact />
        </div>
      </header>

      <div className="nex-shell-side">
        <div className="flex items-center justify-between gap-3">
          {logo}
          <NotificationBell />
        </div>
        <AppSideNav
          label={t("navLabel")}
          groups={[
            { items: main.map(toItem) },
            { title: t("practice"), items: practice.map(toItem) },
            ...(areas.length ? [{ title: t("areas"), items: areas.map(toItem) }] : []),
            { end: true, items: account.map(toItem) },
          ]}
        />
        <AccountTrigger panelId={panelId} label={t("account")} name={name} />
      </div>

      <div id="main" tabIndex={-1} className="nex-shell-main">
        {children}
      </div>

      <div className="nex-shell-tabs">
        <AppTabBar
          label={t("navLabel")}
          moreLabel={t("more")}
          panelId={`more-panel-${locale}`}
          // The dock has room for one word; the full label stays everywhere else.
          items={phone.dock.map((item) => ({
            ...toItem(item),
            ...(item.key === "mentors" && { label: t("mentorsShort") }),
          }))}
          more={phone.more.map(toItem)}
        />
      </div>

      <AccountPanel id={panelId} label={t("account")} name={name} email={me.email}>
        <LocaleSwitch />
        <ThemeSwitch />
        <LogoutButton />
      </AccountPanel>
    </div>
  );
}
