"use client";

import { useLocale, useTranslations } from "next-intl";
import { useEffect, useLayoutEffect, useState } from "react";

type Theme = "auto" | "light" | "dark";
const COOKIE = "nex-theme";
const YEAR = 60 * 60 * 24 * 365;

/**
 * Runs before first paint (inline in <head>) so the saved theme never
 * flashes. "auto" = no attribute = tokens follow prefers-color-scheme.
 * Stored in a cookie so a server render can read it later if needed.
 */
export const themeBootScript = `(function(){try{var d=document.documentElement,c=document.cookie;var t=c.match(/(?:^|; )${COOKIE}=(light|dark)/);if(t)d.dataset.theme=t[1];if(/(?:^|; )nex-motion=reduce/.test(c))d.dataset.motion="reduce"}catch(e){}})()`;

/** Keeps the browser chrome on the same color as the page. */
function syncThemeColor() {
  const bg = getComputedStyle(document.documentElement).getPropertyValue("--nex-color-bg").trim();
  if (!bg) return;
  for (const meta of document.querySelectorAll('meta[name="theme-color"]')) meta.setAttribute("content", bg);
}

function apply(theme: Theme) {
  const d = document.documentElement;
  if (theme === "auto") delete d.dataset.theme;
  else d.dataset.theme = theme;
  document.cookie = `${COOKIE}=${theme}; path=/; max-age=${YEAR}; samesite=lax`;
  syncThemeColor();
}

/**
 * A language change re-renders <html>, which drops the attributes the boot
 * script set. Put the saved choices back before the browser paints.
 */
function restorePreferences() {
  const d = document.documentElement;
  const saved = document.cookie.match(new RegExp(`(?:^|; )${COOKIE}=(light|dark)`));
  if (saved) d.dataset.theme = saved[1];
  if (/(?:^|; )nex-motion=reduce/.test(document.cookie)) d.dataset.motion = "reduce";
  syncThemeColor();
}

export function ThemeSwitch() {
  const t = useTranslations("theme");
  const [theme, setTheme] = useState<Theme>("auto");

  const locale = useLocale();
  useLayoutEffect(restorePreferences, [locale]);

  // Read what was applied (client only, after hydration).
  useEffect(() => {
    const v = document.documentElement.dataset.theme;
    // eslint-disable-next-line react-hooks/set-state-in-effect -- sync from DOM once
    if (v === "light" || v === "dark") setTheme(v);
  }, [locale]);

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
