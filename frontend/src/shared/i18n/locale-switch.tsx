"use client";

import { useLocale } from "next-intl";
import { Link, usePathname } from "./navigation";

// Shows the TARGET language in its own script (DESIGN.md §8): the one label
// that is never translated. Keeps the current path.
export function LocaleSwitch() {
  const locale = useLocale();
  const pathname = usePathname();
  const target = locale === "ar" ? "en" : "ar";
  return (
    <div className="nex-seg">
      <Link href={pathname} locale={target} lang={target} hrefLang={target}>
        {target === "ar" ? "العربية" : "English"}
      </Link>
    </div>
  );
}
