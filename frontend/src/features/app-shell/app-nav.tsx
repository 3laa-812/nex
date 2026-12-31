"use client";

import { usePathname } from "@/shared/i18n/navigation";
import { MorePanel, SideNav, TabBar, type NavItem } from "@/shared/ui";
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

export function AppTabBar({
  label,
  moreLabel,
  panelId,
  items,
  more,
}: {
  label: string;
  moreLabel: string;
  panelId: string;
  items: AppNavItem[];
  more: AppNavItem[];
}) {
  const pathname = usePathname();
  const current = currentHref(pathname, [...items, ...more]);
  return (
    <>
      <TabBar
        label={label}
        current={current}
        items={items}
        more={{ label: moreLabel, panelId, current: more.some((item) => item.href === current) }}
      />
      <MorePanel id={panelId} label={moreLabel} current={current} items={more} />
    </>
  );
}
