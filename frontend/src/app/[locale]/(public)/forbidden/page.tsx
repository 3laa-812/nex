import { getTranslations, setRequestLocale } from "next-intl/server";
import { Link } from "@/shared/i18n/navigation";
import { Card } from "@/shared/ui";

// Public on purpose: a forbidden page behind a guard is a redirect loop.
export default async function ForbiddenPage({ params }: PageProps<"/[locale]/forbidden">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations({ locale, namespace: "forbidden" });

  return (
    <section className="mx-auto w-full max-w-lg flex-1 px-4 py-16">
      <Card tape>
        <p className="nex-hand">{t("tag")}</p>
        <h1 className="mt-2 text-2xl font-bold">{t("title")}</h1>
        <p className="mt-3 text-muted">{t("body")}</p>
        <Link href="/home" className="mt-6 inline-block text-accent-text underline">
          {t("backHome")}
        </Link>
      </Card>
    </section>
  );
}
