"use client";

import { useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { useRouter } from "@/shared/i18n/navigation";
import { Button } from "@/shared/ui";

type Problem = { detail?: string };

export function VerifyEmailForm({ token }: { token: string }) {
  const t = useTranslations("auth");
  const router = useRouter();
  	const [state, setState] = useState<"working" | "done" | "error">(
		token ? "working" : "error",
	);
	const [error, setError] = useState(token ? "" : t("invalidLink"));

	useEffect(() => {
		if (!token) return;
    let active = true;
    const verify = async () => {
      try {
        const res = await fetch("/api/v1/auth/email/verify", {
          method: "POST",
          headers: { "content-type": "application/json" },
          body: JSON.stringify({ token }),
        });
        if (!active) return;
        if (!res.ok) {
          let detail = t("failed");
          try {
            const body = (await res.json()) as Problem;
            if (body.detail) detail = body.detail;
          } catch {
            // no body
          }
          setError(detail);
          setState("error");
          return;
        }
        setState("done");
        router.replace("/home");
        router.refresh();
      } catch {
        if (!active) return;
        setError(t("failed"));
        setState("error");
      }
    };
    void verify();
    return () => {
      active = false;
    };
  }, [token, router, t]);

  return (
    <div className="space-y-4">
      {state === "working" && <p>{t("verifying")}</p>}
      {state === "done" && <p>{t("verified")}</p>}
      {state === "error" && (
        <>
          <p className="nex-error" role="alert">
            {error}
          </p>
          <Button variant="secondary" size="sm" onClick={() => router.replace("/sign-in")}>
            {t("backToSignIn")}
          </Button>
        </>
      )}
    </div>
  );
}
