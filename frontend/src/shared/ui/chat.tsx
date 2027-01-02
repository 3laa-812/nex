"use client";

import { useEffect, useRef, type ReactNode } from "react";

/** A message list that stays at the newest line unless the reader scrolled up. */
export function ChatLog({ label, count, children }: { label: string; count: number; children: ReactNode }) {
  const box = useRef<HTMLDivElement>(null);
  const following = useRef(true);

  useEffect(() => {
    const el = box.current;
    if (el && following.current) el.scrollTop = el.scrollHeight;
  }, [count]);

  return (
    <div
      ref={box}
      className="nex-chat"
      role="log"
      aria-label={label}
      tabIndex={0}
      onScroll={(event) => {
        const el = event.currentTarget;
        following.current = el.scrollHeight - el.scrollTop - el.clientHeight < 48;
      }}
    >
      {children}
    </div>
  );
}

export function ChatMessage({
  author,
  mine,
  actions,
  children,
}: {
  author: string;
  mine?: boolean;
  actions?: ReactNode;
  children: ReactNode;
}) {
  return (
    <div className="nex-msg" data-mine={mine || undefined}>
      <small>{author}</small>
      <p dir="auto">{children}</p>
      {actions}
    </div>
  );
}
