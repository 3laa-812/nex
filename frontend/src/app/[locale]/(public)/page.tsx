import { getTranslations, setRequestLocale } from "next-intl/server";
import { Link } from "@/shared/i18n/navigation";
import { Button, Icon, Rise } from "@/shared/ui";

export default async function LandingPage({ params }: PageProps<"/[locale]">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations({ locale, namespace: "home" });

  // One bold move per screen: the headline (DESIGN.md §0.8).
  return (
    <section className="relative mx-auto flex w-full max-w-(--container-page) flex-1 flex-col justify-center gap-6 px-4 py-16">
      <Rise>
        <p className="nex-hand nex-hero-note">{t("note")}</p>
      </Rise>
      <Rise order={1}>
        <h1 className="nex-display nex-hero-title m-0">{t("title")}</h1>
      </Rise>
      <Rise order={2}>
        <p className="nex-measure m-0 text-lg">{t("lead")}</p>
      </Rise>
      <Rise order={3}>
        <div className="flex flex-wrap items-center gap-6">
          <Button asChild>
            <Link href="/sign-in">{t("cta")}</Link>
          </Button>
          <Link href="/design-system" className="nex-link">
            {t("explore")} <Icon name="handArrow" />
          </Link>
        </div>
      </Rise>
    </section>
  );
}
