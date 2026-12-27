import { Slot } from "@radix-ui/react-slot";
import type { CSSProperties, ReactNode } from "react";

/** Entrance motion for its child; `order` staggers siblings. */
export function Rise({ order = 0, children }: { order?: number; children: ReactNode }) {
  return (
    <Slot className="nex-rise" style={{ "--nex-i": order } as CSSProperties}>
      {children}
    </Slot>
  );
}
