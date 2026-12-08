// Paper grain over page backgrounds only (DESIGN.md §6). Decorative.
export function Grain() {
  return (
    <svg className="nex-grain" aria-hidden="true">
      <filter id="nex-grain">
        <feTurbulence type="fractalNoise" baseFrequency=".8" numOctaves={2} stitchTiles="stitch" />
        <feColorMatrix type="saturate" values="0" />
      </filter>
      <rect width="100%" height="100%" filter="url(#nex-grain)" />
    </svg>
  );
}
