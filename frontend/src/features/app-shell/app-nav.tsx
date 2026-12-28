"use client";

import { usePathname } from "@/shared/i18n/navigation";
import { SideNav, TabBar, type NavItem } from "@/shared/ui";
import { currentHref } from "./destinations";

// The only client code navigation needs: layouts do not re-render on a route
// change, so the current page has to be read in the browser.
export type AppNavItem = NavItem & { match: string };

type Group = { title?: string; end?: boolean; items: AppNavItem[] };

export function AppSideNav({ label, groups }: { label: string; groups: Group[] }) {
  const pathname = usePathname();
  const current = currentHref(pathname, groups.flatMap((group) => group.items));
  return <SideNav label={label} current={current} groups={groups} />;
}

export function AppTabBar({ label, items }: { label: string; items: AppNavItem[] }) {
  const pathname = usePathname();
  return <TabBar label={label} current={currentHref(pathname, items)} items={items} />;
}
