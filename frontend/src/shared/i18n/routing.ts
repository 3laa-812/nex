import { defineRouting } from "next-intl/routing";

// Arabic is the default market language (Egypt). Direction is derived from
// the locale: never hard-code "rtl"/"ltr" in components; use logical CSS
// properties (ms-*, pe-*, start/end) so both directions work.
export const routing = defineRouting({
  locales: ["ar", "en"],
  defaultLocale: "ar",
  localePrefix: "always",
});

export type Locale = (typeof routing.locales)[number];

export const dirOf = (locale: Locale) => (locale === "ar" ? "rtl" : "ltr");
