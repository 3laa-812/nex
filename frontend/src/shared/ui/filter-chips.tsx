import { Link } from "@/shared/i18n/navigation";

/** Filters that live in the URL, so they are links and can be shared. */
export function FilterChips({
  label,
  items,
}: {
  label: string;
  items: readonly { href: string; label: string; current: boolean }[];
}) {
  return (
    <nav aria-label={label} className="flex flex-wrap gap-2">
      {items.map((item) => (
        <Link
          key={item.href}
          href={item.href}
          className="nex-chip no-underline"
          data-tone={item.current ? "ink" : "surface"}
          aria-current={item.current ? "true" : undefined}
        >
          <bdi>{item.label}</bdi>
        </Link>
      ))}
    </nav>
  );
}
