import type { ReactNode } from "react";
import { Icon } from "./icon";

export type Status = "open" | "in_progress" | "in_review" | "verified";
const STEP: Record<Status, number> = { open: 1, in_progress: 2, in_review: 3, verified: 4 };

type Props = {
  status: Status;
  /** Translated label. Status is never shown by color alone. */
  children: ReactNode;
  /** Play the stamp animation (set on a status change, not on first render). */
  stamp?: boolean;
};

export function StatusChip({ status, children, stamp }: Props) {
  const step = STEP[status];
  return (
    <span className="inline-flex items-center gap-3">
      <span className="nex-chip" data-status={status} data-stamp={stamp || undefined}>
        {status === "verified" && <Icon name="check" />}
        {children}
      </span>
      <span className="nex-stepdots" aria-hidden="true">
        {[1, 2, 3, 4].map((i) => (
          <i key={i} data-on={i <= step} />
        ))}
      </span>
    </span>
  );
}
