"use client";

import { useEffect } from "react";
import { Button } from "@/shared/ui";
import { useRouter } from "@/shared/i18n/navigation";
import { signOut } from "../api/session-client";

const CHANNEL = "nex-auth";

/**
 * Sign-out that reaches every tab: the tab that clicked navigates, the others
 * hear it on the channel and follow. Without the broadcast the other tabs keep
 * a stale shell until their next request fails.
 */
export function SignOutButton({ label }: { label: string }) {
  const router = useRouter();

  useEffect(() => {
    if (typeof BroadcastChannel === "undefined") return;
    const channel = new BroadcastChannel(CHANNEL);
    channel.onmessage = (event: MessageEvent<{ type?: string }>) => {
      if (event.data?.type === "signed-out") router.replace("/");
    };
    return () => channel.close();
  }, [router]);

  const onClick = async () => {
    await signOut();
    if (typeof BroadcastChannel !== "undefined") {
      const channel = new BroadcastChannel(CHANNEL);
      channel.postMessage({ type: "signed-out" });
      channel.close();
    }
    router.replace("/");
  };

  return (
    <Button variant="secondary" size="sm" type="button" onClick={() => void onClick()}>
      {label}
    </Button>
  );
}
