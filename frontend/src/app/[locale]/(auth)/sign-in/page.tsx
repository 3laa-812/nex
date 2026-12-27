import { getTranslations, setRequestLocale } from "next-intl/server";
import { AuthForm } from "@/features/auth/auth-form";
import { Heading } from "@/shared/ui";

export const instant = false;

export default async function SignInPage({
  params,
  searchParams,
}: PageProps<"/[locale]/sign-in">) {
  const { locale } = await params;
  const { returnTo } = await searchParams;
  setRequestLocale(locale);
  const t = await getTranslations({ locale, namespace: "auth" });
  const googleClientId = process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID ?? "";
  return (
    <main id="main" className="mx-auto w-full max-w-sm flex-1 px-4 py-16">
      <Heading className="mb-6">{t("signIn")}</Heading>
      <AuthForm googleClientId={googleClientId} returnTo={typeof returnTo === "string" ? returnTo : null} />
    </main>
  );
}
