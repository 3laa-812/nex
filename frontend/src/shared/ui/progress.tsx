const clamp = (value: number) => Math.min(100, Math.max(0, value));

type Props = {
  /** 0-100. */
  value: number;
  /** Spoken label, because the bar carries meaning. */
  label: string;
};

/** A thin track with a sun fill. Screens pass the percentage, never a style. */
export function Progress({ value, label }: Props) {
  return (
    <div
      className="h-3 w-full overflow-hidden rounded-pill border-2 border-line bg-surface"
      role="img"
      aria-label={label}
    >
      <span className="block h-full rounded-pill bg-sun" style={{ inlineSize: `${clamp(value)}%` }} />
    </div>
  );
}
