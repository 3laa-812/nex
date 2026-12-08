"use client";

import { useTranslations } from "next-intl";
import { useEffect, useState } from "react";

type Theme = "auto" | "light" | "dark";
const COOKIE = "nex-theme";
const YEAR = 60 * 60 * 24 * 365;

/**
 * Runs before first paint (inline in <head>) so the saved theme never
 * flashes. "auto" = no attribute = tokens follow prefers-color-scheme.
 * Stored in a cookie so a server render can read it later if needed.
 */
export const themeBootScript = `(function(){try{var d=document.documentElement,c=document.cookie;var t=c.match(/(?:^|; )${COOKIE}=(light|dark)/);if(t)d.dataset.theme=t[1];if(/(?:^|; )nex-motion=reduce/.test(c))d.dataset.motion="reduce"}catch(e){}})()`;

function apply(theme: Theme) {
  const d = document.documentElement;
  if (theme === "auto") delete d.dataset.theme;
  else d.dataset.theme = theme;
  document.cookie = `${COOKIE}=${theme}; path=/; max-age=${YEAR}; samesite=lax`;
}

export function ThemeSwitch() {
  const t = useTranslations("theme");
  const [theme, setTheme] = useState<Theme>("auto");

  // Read what the boot script applied (client only, after hydration).
  useEffect(() => {
    const v = document.documentElement.dataset.theme;
    // eslint-disable-next-line react-hooks/set-state-in-effect -- sync from DOM once
    if (v === "light" || v === "dark") setTheme(v);
  }, []);

  return (
    <div className="nex-seg" role="group" aria-label={t("label")}>
      {(["auto", "light", "dark"] as const).map((v) => (
        <button
          key={v}
          type="button"
          aria-pressed={theme === v}
          onClick={() => {
            setTheme(v);
            apply(v);
          }}
        >
          {t(v)}
        </button>
      ))}
    </div>
  );
}
