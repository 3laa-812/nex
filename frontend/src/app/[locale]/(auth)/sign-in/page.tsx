import { getTranslations, setRequestLocale } from "next-intl/server";
import { AuthForm } from "@/features/auth/auth-form";

export default async function SignInPage({
  params,
}: PageProps<"/[locale]/sign-in">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations({ locale, namespace: "auth" });
  const googleClientId = process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID ?? "";
  return (
    <main id="main" className="mx-auto w-full max-w-sm flex-1 px-4 py-16">
      <h1 className="mb-6 text-2xl font-bold">{t("signIn")}</h1>
      <AuthForm googleClientId={googleClientId} />
    </main>
  );
}
