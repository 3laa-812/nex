"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { Button, Card } from "@/shared/ui";
import type { AuthErrorCode } from "@/shared/auth/errors";
import { exchangeIdToken } from "../api/session-client";

/**
 * Google Identity Services button.
 *
 * The ID token goes straight to the BFF and never touches our storage. When
 * NEXT_PUBLIC_GOOGLE_CLIENT_ID is absent the screen says so instead of showing
 * a button that cannot work — a dead sign-in button is worse than an honest
 * "not configured yet".
 */
export type SignInLabels = {
  button: string;
  working: string;
  retry: string;
  unconfiguredTitle: string;
  unconfiguredBody: string;
  errors: Record<AuthErrorCode, string>;
};

type Props = {
  clientId: string;
  locale: string;
  returnTo: string | null;
  labels: SignInLabels;
};

type GoogleAccounts = {
  accounts: {
    id: {
      initialize: (options: { client_id: string; callback: (r: { credential?: string }) => void }) => void;
      renderButton: (parent: HTMLElement, options: Record<string, string>) => void;
      cancel?: () => void;
    };
  };
};

declare global {
  interface Window {
    google?: GoogleAccounts;
  }
}

const SCRIPT_ID = "google-identity-services";

function loadGoogleIdentity(): Promise<void> {
  if (typeof window === "undefined") return Promise.reject(new Error("no-window"));
  if (window.google?.accounts?.id) return Promise.resolve();

  return new Promise((resolve, reject) => {
    const existing = document.getElementById(SCRIPT_ID) as HTMLScriptElement | null;
    const script = existing ?? document.createElement("script");
    const done = () => resolve();
    const fail = () => reject(new Error("gis-unavailable"));
    script.addEventListener("load", done, { once: true });
    script.addEventListener("error", fail, { once: true });
    if (!existing) {
      script.id = SCRIPT_ID;
      script.src = "https://accounts.google.com/gsi/client";
      script.async = true;
      script.defer = true;
      document.head.appendChild(script);
    }
  });
}

export function GoogleSignIn({ clientId, locale, returnTo, labels }: Props) {
  const holder = useRef<HTMLDivElement>(null);
  const [phase, setPhase] = useState<"idle" | "working" | "error">("idle");
  const [code, setCode] = useState<AuthErrorCode>("unavailable");

  const handleCredential = useCallback(
    async (idToken: string) => {
      setPhase("working");
      const outcome = await exchangeIdToken(idToken, locale);
      if (outcome.ok) {
        // Full navigation: the server must render with the new cookies. An
        // explicit returnTo wins, and the server already validated it.
        window.location.assign(returnTo ?? outcome.next);
        return;
      }
      setCode(outcome.code);
      setPhase("error");
    },
    [locale, returnTo],
  );

  useEffect(() => {
    if (!clientId || !holder.current) return;
    let cancelled = false;

    loadGoogleIdentity()
      .then(() => {
        if (cancelled || !holder.current || !window.google) return;
        window.google.accounts.id.initialize({
          client_id: clientId,
          callback: (response) => {
            if (response.credential) void handleCredential(response.credential);
            else {
              setCode("provider_rejected");
              setPhase("error");
            }
          },
        });
        window.google.accounts.id.renderButton(holder.current, {
          type: "standard",
          theme: "outline",
          size: "large",
          text: "continue_with",
          shape: "pill",
          locale: locale === "ar" ? "ar" : "en",
          width: "320",
        });
      })
      .catch(() => {
        if (cancelled) return;
        setCode("unavailable");
        setPhase("error");
      });

    return () => {
      cancelled = true;
      window.google?.accounts?.id?.cancel?.();
    };
  }, [clientId, handleCredential, locale]);

  if (!clientId) {
    return (
      <Card>
        <h2 className="text-lg font-bold">{labels.unconfiguredTitle}</h2>
        <p className="mt-2 text-muted">{labels.unconfiguredBody}</p>
      </Card>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      <div ref={holder} className="min-h-[44px]" />
      {phase === "working" && (
        <p role="status" aria-live="polite" className="text-muted">
          {labels.working}
        </p>
      )}
      {phase === "error" && (
        <div role="alert" className="flex flex-col gap-3 rounded-md border border-danger p-4">
          <p className="text-danger">{labels.errors[code]}</p>
          <Button variant="secondary" size="sm" type="button" onClick={() => setPhase("idle")}>
            {labels.retry}
          </Button>
        </div>
      )}
    </div>
  );
}
