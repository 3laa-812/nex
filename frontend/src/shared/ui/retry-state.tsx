"use client";

import { useTransition } from "react";
import { useRouter } from "next/navigation";
import { Button } from "./button";
import { ErrorState } from "./states";

/** A failed read, with a retry that re-renders the server page in place. */
export function RetryState({ title, text, action }: { title: string; text: string; action: string }) {
  const router = useRouter();
  const [pending, start] = useTransition();
  return (
    <ErrorState
      title={title}
      text={text}
      action={
        <Button size="sm" variant="secondary" loading={pending} onClick={() => start(() => router.refresh())}>
          {action}
        </Button>
      }
    />
  );
}
