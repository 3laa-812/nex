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

/** Phone navigation: at most four destinations, labels always visible. */
export function TabBar({
  label,
  current,
  items,
}: {
  label: string;
  current: string;
  items: readonly NavItem[];
}) {
  return (
    <nav className="nex-tabbar" aria-label={label}>
      {items.map((item) => (
        <Link
          key={item.href}
          href={item.href}
          aria-current={item.href === current ? "page" : undefined}
        >
          {item.icon && <Icon name={item.icon} />}
          {item.label}
        </Link>
      ))}
    </nav>
  );
}
