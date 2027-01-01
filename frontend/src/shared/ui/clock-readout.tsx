/** A countdown. Not announced every second: screens announce start and end. */
export function ClockReadout({ value, label }: { value: string; label: string }) {
  return (
    <p className="nex-clock" role="timer" aria-label={label} dir="ltr">
      {value}
    </p>
  );
}
