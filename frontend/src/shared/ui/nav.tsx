import type { CSSProperties } from "react";
import { Link } from "@/shared/i18n/navigation";
import { Icon, type IconName } from "./icon";

export type NavItem = { href: string; label: string; icon?: IconName };

type SideProps = {
  label: string;
  /** The page being shown; marked with aria-current. */
  current: string;
  /** A group without a title sits at the top, ungrouped. */
  /** `end` pushes a group to the bottom of a full-height sidebar. */
  groups: readonly { title?: string; end?: boolean; items: readonly NavItem[] }[];
};

/** Desktop navigation at the inline-start edge. Hidden on phones; use TabBar there. */
export function SideNav({ label, current, groups }: SideProps) {
  return (
    <nav className="nex-sidenav" aria-label={label}>
      {groups.map((group, i) => (
        <div key={group.title ?? i} data-end={group.end || undefined}>
          {group.title && <p className="nex-hand">{group.title}</p>}
          {group.items.map((item) => (
            <Link
              key={item.href}
              href={item.href}
              aria-current={item.href === current ? "page" : undefined}
            >
              {item.icon && <Icon name={item.icon} />}
              {item.label}
            </Link>
          ))}
        </div>
      ))}
    </nav>
  );
}

/**
 * Phone navigation: a floating dock of at most four destinations, labels always
 * visible. A sun blob slides to the current one (DESIGN.md §8).
 */
export function TabBar({
  label,
  current,
  items,
  more,
}: {
  label: string;
  current: string;
  items: readonly NavItem[];
  /** A last slot that opens the panel holding every other destination. */
  more?: { label: string; panelId: string; current: boolean };
}) {
  const slots = items.length + (more ? 1 : 0);
  const found = items.findIndex((item) => item.href === current);
  const active = found >= 0 ? found : more?.current ? items.length : -1;
  return (
    <nav
      className="nex-tabbar"
      aria-label={label}
      style={{ "--nex-tabs": slots, "--nex-tab": active } as CSSProperties}
    >
      {active >= 0 && (
        <span className="nex-tabbar-thumb" aria-hidden="true">
          {/* Keyed so the squash replays on every move; the parent slides. */}
          <span key={active} />
        </span>
      )}
      {items.map((item) => (
        <Link
          key={item.href}
          href={item.href}
          aria-current={item.href === current ? "page" : undefined}
        >
          {item.icon && <Icon name={item.icon} />}
          <span>{item.label}</span>
        </Link>
      ))}
      {more && (
        <button type="button" popoverTarget={more.panelId} data-current={more.current || undefined}>
          <Icon name="more" />
          <span>{more.label}</span>
        </button>
      )}
    </nav>
  );
}
