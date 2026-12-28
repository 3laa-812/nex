"use client";

import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { useRouter } from "@/shared/i18n/navigation";
import { Button, PasswordInput } from "@/shared/ui";

type Problem = { code?: string; detail?: string };

export function ResetPasswordForm({ token }: { token: string }) {
  const t = useTranslations("auth");
  const router = useRouter();
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [loading, setLoading] = useState(false);
  const [done, setDone] = useState(false);
  const [error, setError] = useState(token ? "" : t("invalidLink"));

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    if (!token) {
      setError(t("invalidLink"));
      return;
    }
    if (password !== confirm) {
      setError(t("passwordMismatch"));
      return;
    }
    setLoading(true);
    try {
      const res = await fetch("/api/v1/auth/password/reset", {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ token, newPassword: password }),
      });
      if (res.ok) {
        setDone(true);
        setPassword("");
        setConfirm("");
        return;
      }
      let body = {} as Problem;
      try {
        body = (await res.json()) as Problem;
      } catch {
        // no body
      }
      setError(body.code === "token_invalid" ? t("invalidLink") : t("resetFailed"));
    } catch {
      setError(t("failed"));
    } finally {
      setLoading(false);
    }
  };

  if (done) {
    return (
      <div className="space-y-4">
        <p className="nex-help" role="status">
          {t("resetDone")}
        </p>
        <Button
          type="button"
          variant="secondary"
          size="sm"
          onClick={() => router.replace("/sign-in")}
        >
          {t("backToSignIn")}
        </Button>
      </div>
    );
  }

  if (!token) {
    return (
      <div className="space-y-4">
        <p className="nex-error" role="alert">
          {t("invalidLink")}
        </p>
        <Button
          type="button"
          variant="secondary"
          size="sm"
          onClick={() => router.replace("/sign-in")}
        >
          {t("backToSignIn")}
        </Button>
      </div>
    );
  }

  return (
    <form onSubmit={onSubmit} className="space-y-4">
      <PasswordInput
        label={t("newPassword")}
        name="newPassword"
        showLabel={t("showPassword")}
        hideLabel={t("hidePassword")}
        autoComplete="new-password"
        value={password}
        onChange={(e) => setPassword(e.target.value)}
        required
        minLength={8}
        maxLength={72}
        help={t("passwordHelp")}
      />
      <PasswordInput
        label={t("confirmPassword")}
        name="confirmPassword"
        showLabel={t("showPassword")}
        hideLabel={t("hidePassword")}
        autoComplete="new-password"
        value={confirm}
        onChange={(e) => setConfirm(e.target.value)}
        required
        minLength={8}
        maxLength={72}
      />
      {error && (
        <p className="nex-error" role="alert">
          {error}
        </p>
      )}
      <Button type="submit" loading={loading} className="w-full">
        {t("resetSubmit")}
      </Button>
    </form>
  );
}
