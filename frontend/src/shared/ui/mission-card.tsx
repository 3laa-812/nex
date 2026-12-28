"use client";

import type { PointerEvent, ReactNode } from "react";
import { Card } from "./card";
import { StatusChip, type Status } from "./chip";

type Props = {
  eyebrow?: string;
  title: string;
  /** Company and due date. */
  brief: string;
  status: Status;
  statusLabel: string;
  /** One primary button; its label depends on the state. */
  action: ReactNode;
};

/** Tilts toward a mouse pointer. Touch and reduced motion stay flat (CSS). */
function tilt(e: PointerEvent<HTMLDivElement>) {
  if (e.pointerType !== "mouse") return;
  const box = e.currentTarget.getBoundingClientRect();
  e.currentTarget.style.setProperty(
    "--x",
    String((e.clientX - box.left) / box.width - 0.5),
  );
  e.currentTarget.style.setProperty(
    "--y",
    String((e.clientY - box.top) / box.height - 0.5),
  );
}

function flat(e: PointerEvent<HTMLDivElement>) {
  e.currentTarget.style.removeProperty("--x");
  e.currentTarget.style.removeProperty("--y");
}

export function MissionCard({
  eyebrow,
  title,
  brief,
  status,
  statusLabel,
  action,
}: Props) {
  return (
    <div className="nex-tilt" onPointerMove={tilt} onPointerLeave={flat}>
      <Card tone="sun">
        {eyebrow && <span className="nex-hand">{eyebrow}</span>}
        <h3 className="m-0 text-subtitle font-black">{title}</h3>
        <p className="m-0 text-sm">{brief}</p>
        <span className="self-start">
          <StatusChip status={status}>{statusLabel}</StatusChip>
        </span>
        <span className="self-start">{action}</span>
      </Card>
    </div>
  );
}
