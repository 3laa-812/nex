import type { ComponentProps, ReactNode } from "react";
import { cn } from "@/shared/lib/cn";

type Props = ComponentProps<"div"> & {
  tone?: "surface" | "sun" | "soft" | "ink";
  /** Slight tilt; alternate between neighbours. Mirrors in RTL. */
  tilt?: "start" | "end";
  /** Hover lift (cards that are links or buttons). */
  lift?: boolean;
  /** Yellow tape over the block-start / inline-start corner. Max two per screen. */
  tape?: boolean;
  /** Handwritten note pinned at the inline-end corner. */
  note?: ReactNode;
};

export function Card({ tone = "surface", tilt, lift, tape, note, className, children, ...props }: Props) {
  return (
    <div
      className={cn("nex-card", className)}
      data-tone={tone}
      data-tilt={tilt}
      data-lift={lift || undefined}
      {...props}
    >
      {tape && <span className="nex-tape" aria-hidden="true" />}
      {note && <span className="nex-hand-note">{note}</span>}
      {children}
    </div>
  );
}
