import { getTranslations, setRequestLocale } from "next-intl/server";
import { ResetPasswordForm } from "@/features/auth/reset-password-form";
import { Heading } from "@/shared/ui";

export const instant = false;

export default async function ResetPasswordPage({
  params,
  searchParams,
}: PageProps<"/[locale]/reset-password">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const { token } = await searchParams;
  const t = await getTranslations({ locale, namespace: "auth" });
  const value = Array.isArray(token) ? (token[0] ?? "") : (token ?? "");
  return (
    <main id="main" className="mx-auto w-full max-w-sm flex-1 px-4 py-16">
      <Heading className="mb-6">{t("resetTitle")}</Heading>
      <ResetPasswordForm token={value} />
    </main>
  );
}
