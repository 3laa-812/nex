type Props = {
  total: number;
  /** Verified steps. */
  done: number;
  /** Whether the step after them is in progress. */
  active?: boolean;
  /** Says the progress in words. */
  label: string;
};

/** One filled step per piece of verified work. */
export function Staircase({ total, done, active = false, label }: Props) {
  return (
    <div className="nex-stair" role="img" aria-label={label}>
      {Array.from({ length: total }, (_, i) => (
        <i
          key={i}
          data-state={i < done ? "done" : active && i === done ? "active" : undefined}
          style={{ blockSize: `${30 + (70 * i) / Math.max(1, total - 1)}%` }}
        />
      ))}
    </div>
  );
}
