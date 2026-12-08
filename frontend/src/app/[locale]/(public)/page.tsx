import { getTranslations, setRequestLocale } from "next-intl/server";
import { Link } from "@/shared/i18n/navigation";
import { Button, Icon } from "@/shared/ui";

export default async function LandingPage({ params }: PageProps<"/[locale]">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations({ locale, namespace: "home" });

  // One bold move per screen: the headline (DESIGN.md §0.8).
  return (
    <section className="relative mx-auto flex w-full max-w-(--container-page) flex-1 flex-col justify-center gap-6 px-4 py-16">
      <p className="nex-hand nex-rise text-[length:var(--nex-hand-md)] text-accent-text [rotate:calc(-3deg*var(--nex-dir))]">
        {t("note")}
      </p>
      <h1
        className="nex-display nex-rise m-0 max-w-[12ch] text-[clamp(48px,9vw,96px)]"
        style={{ "--nex-i": 1 } as React.CSSProperties}
      >
        {t("title")}
      </h1>
      <p className="nex-rise m-0 max-w-[60ch] text-lg" style={{ "--nex-i": 2 } as React.CSSProperties}>
        {t("lead")}
      </p>
      <div className="nex-rise flex flex-wrap items-center gap-6" style={{ "--nex-i": 3 } as React.CSSProperties}>
        <Button asChild>
          <Link href="/sign-in">{t("cta")}</Link>
        </Button>
        <Link href="/design-system" className="nex-link">
          {t("explore")} <Icon name="arrow" />
        </Link>
      </div>
    </section>
  );
}
