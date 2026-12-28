"use client";

import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { useLocale, useTranslations } from "next-intl";
import { useRouter } from "@/shared/i18n/navigation";
import { landingPath, localeLessPath, safeReturnTo } from "@/shared/auth/roles";
import { Button, Input, PasswordInput } from "@/shared/ui";

type Mode = "login" | "register" | "forgot" | "restore";

type GoogleAccounts = {
  accounts: {
    id: {
      initialize(opts: { client_id: string; callback: (r: { credential: string }) => void }): void;
      renderButton(el: HTMLElement, opts: Record<string, unknown>): void;
    };
  };
};

declare global {
  interface Window {
    google?: GoogleAccounts;
  }
}

type Problem = { code?: string; detail?: string };

async function postJSON<T>(url: string, body: unknown): Promise<{ ok: boolean; status: number; data: T }> {
  const res = await fetch(url, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(body),
  });
  let data = {} as T;
  try {
    data = (await res.json()) as T;
  } catch {
    // empty body
  }
  return { ok: res.ok, status: res.status, data };
}

export function AuthForm({
  googleClientId,
  returnTo,
}: {
  googleClientId: string;
  /** A safe, locale-prefixed path the guard that sent the user here wanted. */
  returnTo?: string | null;
}) {
  const t = useTranslations("auth");
  const locale = useLocale();
  const router = useRouter();
  const [mode, setMode] = useState<Mode>("login");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [needResend, setNeedResend] = useState(false);
  const googleRef = useRef<HTMLDivElement>(null);
  // Land where the guard wanted the user, else where their role and onboarding
  // state say they belong. Bootstrap is the only extra round trip.
  const goHome = useCallback(async () => {
    let onboardingDone = true;
    let roles: string[] = [];
    try {
      const res = await fetch("/api/v1/me/bootstrap");
      if (res.ok) {
        const body = (await res.json()) as { onboardingDone?: boolean; user?: { roles?: string[] } };
        onboardingDone = body.onboardingDone ?? true;
        roles = body.user?.roles ?? [];
      }
    } catch {
      // A failed bootstrap still lands somewhere safe.
    }
    const target = safeReturnTo(returnTo, locale) ?? landingPath(locale, roles, onboardingDone);
    router.replace(localeLessPath(target, locale));
    router.refresh();
  }, [locale, returnTo, router]);

  useEffect(() => {
    if (!googleClientId || !googleRef.current || mode !== "login") return;
    const render = () => {
      if (!window.google || !googleRef.current) return;
      window.google.accounts.id.initialize({
        client_id: googleClientId,
        callback: async (response) => {
          setError("");
          setLoading(true);
          const r = await postJSON<Problem>("/api/v1/auth/exchange", { idToken: response.credential });
          setLoading(false);
          if (r.ok) {
            goHome();
            return;
          }
          setError(r.data.detail ?? t("failed"));
        },
      });
      window.google.accounts.id.renderButton(googleRef.current, {
        theme: "outline",
        size: "large",
        width: 320,
        text: "signin_with",
      });
    };
    if (window.google) {
      render();
      return;
    }
    const script = document.createElement("script");
    script.src = "https://accounts.google.com/gsi/client";
    script.async = true;
    script.onload = render;
    document.head.appendChild(script);
  	}, [googleClientId, mode, t, goHome]);

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    setMessage("");
    setNeedResend(false);
    setLoading(true);
    try {
      if (mode === "login") {
        const r = await postJSON<Problem>("/api/v1/auth/email/login", { email, password });
        if (r.ok) {
          goHome();
          return;
        }
        if (r.data.code === "email_not_verified") {
          setNeedResend(true);
        }
        setError(r.data.detail ?? t("failed"));
      	      } else if (mode === "restore") {
	        const r = await postJSON<Problem>("/api/v1/auth/account/restore", { email, password });
	        if (r.ok) {
	          goHome();
	          return;
	        }
	        setError(r.data.detail ?? t("failed"));
	      } else if (mode === "register") {
        const r = await postJSON<Problem>("/api/v1/auth/email/register", {
          email,
          password,
          displayName,
        });
        if (r.ok) {
          setMessage(t("checkEmail"));
          setNeedResend(true);
          setPassword("");
          return;
        }
        setError(r.data.detail ?? t("failed"));
      } else {
        const r = await postJSON<Problem>("/api/v1/auth/password/forgot", { email });
        if (r.ok) {
          setMessage(t("resetSent"));
          return;
        }
        setError(r.data.detail ?? t("failed"));
      }
    } catch {
      setError(t("failed"));
    } finally {
      setLoading(false);
    }
  };

  const resend = async () => {
    setError("");
    setLoading(true);
    const r = await postJSON<Problem>("/api/v1/auth/email/resend", { email });
    setLoading(false);
    if (r.ok) {
      setMessage(t("checkEmail"));
      return;
    }
    setError(r.data.detail ?? t("failed"));
  };

  return (
    <div className="space-y-6">
      <div className="flex gap-2">
        <Button
          type="button"
          variant={mode === "login" ? "primary" : "secondary"}
          size="sm"
          onClick={() => {
            setMode("login");
            setError("");
            setMessage("");
          }}
        >
          {t("signIn")}
        </Button>
        <Button
          type="button"
          variant={mode === "register" ? "primary" : "secondary"}
          size="sm"
          onClick={() => {
            setMode("register");
            setError("");
            setMessage("");
          }}
        >
          {t("createAccount")}
        </Button>
      </div>

      {mode === "login" && googleClientId && (
        <div className="space-y-3">
          <div ref={googleRef} />
          <p className="text-center text-sm text-muted">{t("orEmail")}</p>
        </div>
      )}

      <form onSubmit={onSubmit} className="space-y-4">
        {mode === "register" && (
          <Input
            label={t("name")}
            name="displayName"
            autoComplete="name"
            value={displayName}
            onChange={(e) => setDisplayName(e.target.value)}
            required
            maxLength={80}
          />
        )}
        <Input
          label={t("email")}
          name="email"
          type="email"
          ltrData
          autoComplete="email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          required
        />
        {mode === "restore" && (
          <p className="text-sm text-muted">{t("restoreHint")}</p>
        )}
        {mode !== "forgot" && (
          <PasswordInput
            label={t("password")}
            name="password"
            showLabel={t("showPassword")}
            hideLabel={t("hidePassword")}
            autoComplete={mode === "login" || mode === "restore" ? "current-password" : "new-password"}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            minLength={mode === "register" ? 8 : undefined}
            help={mode === "register" ? t("passwordHelp") : undefined}
          />
        )}
        {error && (
          <p className="nex-error" role="alert">
            {error}
          </p>
        )}
        {message && (
          <p className="nex-help" role="status">
            {message}
          </p>
        )}
        <Button type="submit" loading={loading} className="w-full">
          {mode === "login"
            ? t("signIn")
            : mode === "register"
              ? t("createAccount")
              : mode === "restore"
                ? t("restoreAccount")
                : t("sendReset")}
        </Button>
      </form>

      {needResend && (
        <Button type="button" variant="secondary" size="sm" loading={loading} onClick={resend}>
          {t("resendVerification")}
        </Button>
      )}

      {mode === "login" && (
        <div className="flex flex-wrap gap-4">
          <Button
            type="button"
            variant="text"
            onClick={() => {
              setMode("forgot");
              setError("");
              setMessage("");
            }}
          >
            {t("forgotPassword")}
          </Button>
          <Button
            type="button"
            variant="text"
            onClick={() => {
              setMode("restore");
              setError("");
              setMessage("");
            }}
          >
            {t("restoreAccount")}
          </Button>
        </div>
      )}
    </div>
  );
}
