import { getTranslations, setRequestLocale } from "next-intl/server";
import { VerifyEmailForm } from "@/features/auth/verify-email-form";

export const instant = false;

export default async function VerifyEmailPage({
  params,
  searchParams,
}: PageProps<"/[locale]/verify-email">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const { token } = await searchParams;
  const t = await getTranslations({ locale, namespace: "auth" });
  const value = Array.isArray(token) ? (token[0] ?? "") : (token ?? "");
  return (
    <main id="main" className="mx-auto w-full max-w-sm flex-1 px-4 py-16">
      <h1 className="mb-6 text-2xl font-bold">{t("verifyTitle")}</h1>
      <VerifyEmailForm token={value} />
    </main>
  );
}
