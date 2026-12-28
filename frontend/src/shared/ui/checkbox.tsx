import type { ComponentProps } from "react";

type Props = Omit<ComponentProps<"input">, "type"> & { label: string };

/** A checkbox at the inline-start edge of its label. */
export function Checkbox({ label, ...props }: Props) {
  return (
    <label className="nex-check">
      <input type="checkbox" {...props} />
      <span>{label}</span>
    </label>
  );
}

/** An on/off setting that applies at once. "On" is the inline-end side. */
export function Switch({ label, ...props }: Props) {
  return (
    <label className="nex-check">
      <input type="checkbox" role="switch" className="nex-switch" {...props} />
      <span>{label}</span>
    </label>
  );
}
