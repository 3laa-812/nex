import type { ReactNode } from "react";
import { Avatar } from "./avatar";

// Built on the native popover: opens, light-dismisses, closes on Escape and
// returns focus without any script. Several triggers can share one panel.

export function AccountTrigger({
  panelId,
  label,
  name,
  compact = false,
}: {
  panelId: string;
  label: string;
  name: string;
  /** Avatar only, for the phone top bar. The name stays in the accessible name. */
  compact?: boolean;
}) {
  return (
    <button type="button" className="nex-account-trigger" popoverTarget={panelId} data-compact={compact}>
      <Avatar name={name} />
      <span className="sr-only">{label}:</span>{" "}
      <bdi className={compact ? "sr-only" : "nex-account-name"}>{name}</bdi>
    </button>
  );
}

export function AccountPanel({
  id,
  label,
  name,
  email,
  children,
}: {
  id: string;
  label: string;
  name: string;
  email: string;
  children: ReactNode;
}) {
  return (
    <div id={id} popover="auto" role="dialog" aria-label={label} className="nex-account-panel">
      <p>
        <bdi>{name}</bdi>
        <span dir="ltr">{email}</span>
      </p>
      {children}
    </div>
  );
}
