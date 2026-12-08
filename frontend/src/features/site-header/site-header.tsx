import { getTranslations } from "next-intl/server";
import { LocaleSwitch } from "@/shared/i18n/locale-switch";
import { Link } from "@/shared/i18n/navigation";
import { Logo } from "@/shared/ui";
import { ThemeSwitch } from "@/shared/ui/theme";

// Logo at inline-start, switches at inline-end (DESIGN.md §8 Navigation).
export async function SiteHeader({ locale }: { locale: string }) {
  const t = await getTranslations({ locale, namespace: "nav" });
  return (
    <header className="sticky top-0 z-(--nex-z-sticky) border-b-[length:var(--nex-border)] border-line bg-bg">
      <div className="mx-auto flex min-h-16 max-w-(--container-page) flex-wrap items-center gap-4 px-4 py-2">
        <Link href="/" aria-label={t("home")} className="no-underline">
          <Logo />
        </Link>
        <div className="ms-auto flex flex-wrap items-center gap-2">
          <LocaleSwitch />
          <ThemeSwitch />
        </div>
      </div>
    </header>
  );
}
