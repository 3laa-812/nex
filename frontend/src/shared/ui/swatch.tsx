/** A color token chip for the design-system gallery. */
export function Swatch({ name }: { name: string }) {
  return (
    <span
      className="h-12 rounded-md border-nex border-line"
      style={{ background: `var(--nex-color-${name})` }}
    />
  );
}
