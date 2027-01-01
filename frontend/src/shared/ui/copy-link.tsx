"use client";

import { useState } from "react";
import { Button } from "./button";
import { Input } from "./field";

/** A same-site link to hand to someone, shown in full and copied with the origin. */
export function CopyLink({
  label,
  help,
  path,
  copyLabel,
  copiedLabel,
}: {
  label: string;
  help?: string;
  path: string;
  copyLabel: string;
  copiedLabel: string;
}) {
  const [copied, setCopied] = useState(false);
  return (
    <div className="grid justify-items-start gap-3">
      <div className="justify-self-stretch">
        <Input label={label} help={help} ltrData readOnly value={path} />
      </div>
      <Button
        size="sm"
        variant="secondary"
        onClick={async () => {
          try {
            await navigator.clipboard.writeText(window.location.origin + path);
            setCopied(true);
          } catch {
            // The link stays selectable in the field above.
          }
        }}
      >
        {copied ? copiedLabel : copyLabel}
      </Button>
    </div>
  );
}
