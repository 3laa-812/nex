"use client";

import { Link } from "@/shared/i18n/navigation";
import { Icon } from "./icon";
import type { NavItem } from "./nav";

/** The phone menu behind the dock's "More". A native popover, like the account panel. */
export function MorePanel({
  id,
  label,
  current,
  items,
}: {
  id: string;
  label: string;
  current: string;
  items: readonly NavItem[];
}) {
  return (
    <div id={id} popover="auto" role="dialog" aria-label={label} className="nex-more">
      {items.map((item) => (
        <Link
          key={item.href}
          href={item.href}
          aria-current={item.href === current ? "page" : undefined}
          // A client navigation keeps the page, so the panel has to close itself.
          onClick={(event) => event.currentTarget.closest<HTMLElement>("[popover]")?.hidePopover?.()}
        >
          {item.icon && <Icon name={item.icon} />}
          {item.label}
        </Link>
      ))}
    </div>
  );
}
