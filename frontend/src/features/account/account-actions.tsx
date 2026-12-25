"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { useRouter } from "@/shared/i18n/navigation";
import { Button } from "@/shared/ui";

export function AccountActions() {
  const t = useTranslations("settings");
  const router = useRouter();
  const [busy, setBusy] = useState<"export" | "delete" | null>(null);
  const [error, setError] = useState("");

  const exportData = async () => {
    setError("");
    setBusy("export");
    try {
      const res = await fetch("/api/v1/me/export");
      if (!res.ok) {
        setError(t("failed"));
        return;
      }
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = "nex-export.json";
      a.click();
      URL.revokeObjectURL(url);
    } catch {
      setError(t("failed"));
    } finally {
      setBusy(null);
    }
  };

  const deleteAccount = async () => {
    if (!window.confirm(t("deleteConfirm"))) return;
    setError("");
    setBusy("delete");
    try {
      const res = await fetch("/api/v1/me/deletion", { method: "POST" });
      if (!res.ok) {
        setError(t("failed"));
        return;
      }
      await fetch("/api/v1/auth/logout", { method: "POST" }).catch(() => undefined);
      router.replace("/sign-in");
      router.refresh();
    } catch {
      setError(t("failed"));
    } finally {
      setBusy(null);
    }
  };

  return (
    <div className="space-y-4">
      <div className="space-y-2">
        <Button type="button" variant="secondary" loading={busy === "export"} onClick={exportData}>
          {t("export")}
        </Button>
        <p className="text-sm text-muted">{t("exportHelp")}</p>
      </div>
      <div className="space-y-2">
        <Button type="button" variant="secondary" loading={busy === "delete"} onClick={deleteAccount}>
          {t("delete")}
        </Button>
        <p className="text-sm text-muted">{t("deleteHelp")}</p>
      </div>
      {error && (
        <p className="nex-error" role="alert">
          {error}
        </p>
      )}
    </div>
  );
}
