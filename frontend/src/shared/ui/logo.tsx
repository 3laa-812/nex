// NEX lockup: blob-and-stairs mark + wordmark with the X tilted 9°.
// The wordmark stays Latin and LTR in Arabic; the mark never mirrors here.
export function Logo({ size = 30, label = "NEX" }: { size?: number; label?: string }) {
  return (
    <span className="nex-logo" style={{ fontSize: size }} aria-label={label} role="img">
      <svg width={size * 1.1} height={size * 1.05} viewBox="0 0 58 56" aria-hidden="true">
        <path
          d="M6 14C10 2 34 0 46 8C58 16 56 38 44 48C32 58 8 54 3 38C0 30 2 22 6 14Z"
          style={{ fill: "var(--nex-sun-300)" }}
        />
        <path
          d="M12 42L12 34C20 33 25 35 30 34L31 26C37 25 41 27 46 26L46 16"
          style={{ fill: "none", stroke: "var(--nex-ink-600)" }}
          strokeWidth="4.5"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
        <circle cx="46" cy="10" r="4.5" style={{ fill: "var(--nex-pink-400)" }} />
      </svg>
      <span aria-hidden="true">
        NE<b>X</b>
      </span>
    </span>
  );
}
