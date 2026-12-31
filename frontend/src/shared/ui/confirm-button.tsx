"use client";

import { useState } from "react";
import { Banner } from "./banner";
import { Button } from "./button";

/** An action that cannot be undone: it says what will happen before doing it. */
export function ConfirmButton({
  label,
  confirmLabel,
  dismissLabel,
  warning,
  pending,
  disabled,
  onConfirm,
}: {
  label: string;
  confirmLabel: string;
  dismissLabel: string;
  warning: string;
  pending?: boolean;
  disabled?: boolean;
  onConfirm: () => void;
}) {
  const [asking, setAsking] = useState(false);
  if (!asking) {
    return (
      <Button size="sm" variant="secondary" disabled={disabled} onClick={() => setAsking(true)}>
        {label}
      </Button>
    );
  }
  return (
    <div className="grid justify-items-start gap-3">
      <Banner tone="warning">{warning}</Banner>
      <div className="flex flex-wrap gap-3">
        <Button size="sm" loading={pending} disabled={disabled} onClick={onConfirm}>
          {confirmLabel}
        </Button>
        <Button size="sm" variant="text" onClick={() => setAsking(false)}>
          {dismissLabel}
        </Button>
      </div>
    </div>
  );
}
