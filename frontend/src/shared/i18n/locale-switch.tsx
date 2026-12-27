"use client";

import { useLocale } from "next-intl";
import type { MouseEvent } from "react";
import { Link, usePathname, useRouter } from "./navigation";

// Shows the TARGET language in its own script (DESIGN.md §8): the one label
// that is never translated. Keeps the current path and query string, so a
// reset or verification link survives a language change.
export function LocaleSwitch() {
  const locale = useLocale();
  const pathname = usePathname();
  const router = useRouter();
  const target = locale === "ar" ? "en" : "ar";

  function keepQuery(event: MouseEvent) {
    const { search, hash } = window.location;
    const newTab = event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0;
    if (newTab || (!search && !hash)) return;
    event.preventDefault();
    router.replace(`${pathname}${search}${hash}`, { locale: target });
  }

  return (
    <div className="nex-seg">
      <Link href={pathname} locale={target} lang={target} hrefLang={target} onClick={keepQuery}>
        {target === "ar" ? "العربية" : "English"}
      </Link>
    </div>
  );
}
