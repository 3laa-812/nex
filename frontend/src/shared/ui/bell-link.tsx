import { Link } from "@/shared/i18n/navigation";
import { Icon } from "./icon";

/** The inbox shortcut. The count is part of the name, so the badge is decorative. */
export function BellLink({ href, label, badge }: { href: string; label: string; badge?: string }) {
  return (
    <Link href={href} aria-label={label} className="nex-icon-btn nex-bell">
      <Icon name="bell" />
      {badge && (
        <span className="nex-bell-count" aria-hidden="true" dir="ltr">
          {badge}
        </span>
      )}
    </Link>
  );
}
