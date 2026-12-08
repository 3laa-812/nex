import type { Metadata, Viewport } from "next";
import { notFound } from "next/navigation";
import { hasLocale, NextIntlClientProvider } from "next-intl";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { dirOf, routing } from "@/shared/i18n/routing";
import { QueryProvider } from "@/shared/api/query-provider";
import { Grain } from "@/shared/ui";
import { themeBootScript } from "@/shared/ui/theme";
import "@/shared/ui/fonts";
import "../globals.css";

export const metadata: Metadata = {
  title: { default: "NEX", template: "%s · NEX" },
  description: "NEX: your next step. Turn your potential into proof.",
};

export const viewport: Viewport = {
  themeColor: [
    { media: "(prefers-color-scheme: light)", color: "#F6F0E4" }, // --nex-paper-200
    { media: "(prefers-color-scheme: dark)", color: "#0E1240" }, // --nex-ink-900
  ],
};

export function generateStaticParams() {
  return routing.locales.map((locale) => ({ locale }));
}

export default async function LocaleLayout({ children, params }: LayoutProps<"/[locale]">) {
  const { locale } = await params; // params is async in Next 16
  if (!hasLocale(routing.locales, locale)) notFound();
  setRequestLocale(locale);
  const t = await getTranslations({ locale, namespace: "nav" });

  // lang + dir are set on the server from the route: no flash, no layout shift.
  return (
    <html lang={locale} dir={dirOf(locale)} suppressHydrationWarning>
      <head>
        <script dangerouslySetInnerHTML={{ __html: themeBootScript }} />
      </head>
      <body className="flex min-h-dvh flex-col">
        <a href="#main" className="nex-skip">
          {t("skip")}
        </a>
        <NextIntlClientProvider>
          <QueryProvider>{children}</QueryProvider>
        </NextIntlClientProvider>
        <Grain />
      </body>
    </html>
  );
}
