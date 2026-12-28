import type { ReactNode } from "react";
import { Icon } from "./icon";

type EmptyProps = {
  /** Handwritten headline. */
  title: string;
  /** One line saying what will appear here. */
  text: string;
  action?: ReactNode;
};

/** A staircase with a missing step, then one primary action. */
export function EmptyState({ title, text, action }: EmptyProps) {
  return (
    <div className="nex-state">
      <svg className="nex-state-art" viewBox="0 0 160 90" aria-hidden="true">
        <path d="M6 84h34V62h34M108 40V18h46" />
        <path d="M74 62V40h34" strokeDasharray="6 8" />
      </svg>
      <p className="nex-hand">{title}</p>
      <p>{text}</p>
      {action}
    </div>
  );
}

/** What happened and the fix. No error codes in the main line. */
export function ErrorState({ title, text, action }: EmptyProps) {
  return (
    <div className="nex-state" role="alert">
      <Icon name="warning" className="nex-state-icon" />
      <p>
        <b>{title}</b>
      </p>
      <p>{text}</p>
      {action}
    </div>
  );
}

/** Loading placeholder; the shimmer travels toward the inline-end. */
export function Skeleton({ label, lines = 3 }: { label: string; lines?: number }) {
  return (
    <div className="nex-skeleton" role="status" aria-label={label}>
      {Array.from({ length: lines }, (_, i) => (
        <span key={i} />
      ))}
    </div>
  );
}
