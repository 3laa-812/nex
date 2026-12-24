"use client";

import { useEffect } from "react";
import { refreshSession } from "../api/session-client";

/**
 * A Server Component cannot rotate cookies, so a page load with an expired
 * access token looks signed out even when the refresh token is still good.
 * The sign-in screen runs this first: one rotation attempt, then straight back
 * to where the visitor was going. With no refresh cookie it does nothing.
 */
export function SilentRefresh({ fallback }: { fallback: string }) {
  useEffect(() => {
    let cancelled = false;
    void refreshSession().then((rotated) => {
      if (!cancelled && rotated) window.location.replace(fallback);
    });
    return () => {
      cancelled = true;
    };
  }, [fallback]);

  return null;
}
