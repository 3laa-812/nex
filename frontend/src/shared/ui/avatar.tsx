type Props = {
  name: string;
  tone?: "pink" | "sun";
  size?: "md" | "lg";
};

/** First letter of the first two words; Arabic initials are never tracked. */
export function initials(name: string): string {
  return name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((word) => [...word][0] ?? "")
    .join("")
    .toUpperCase();
}

/** Decorative: always show the name as text next to it. */
export function Avatar({ name, tone = "pink", size = "md" }: Props) {
  return (
    <span className="nex-avatar" data-tone={tone} data-size={size} aria-hidden="true">
      {initials(name)}
    </span>
  );
}
