import { getTranslations, setRequestLocale } from "next-intl/server";
import { Button } from "@/shared/ui/button";
import { Link } from "@/shared/i18n/navigation";

export default async function LandingPage({ params }: PageProps<"/[locale]">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations("home");
  const app = await getTranslations("app");

  return (
    <main className="mx-auto flex w-full max-w-3xl flex-1 flex-col items-start justify-center gap-6 px-4 py-16">
      <p className="text-sm font-semibold text-spark">
        {app("name")} · {app("tagline")}
      </p>
      <h1 className="text-4xl font-bold leading-tight">{t("title")}</h1>
      <Button asChild>
        <Link href="/sign-in">{t("cta")}</Link>
      </Button>
    </main>
  );
}
