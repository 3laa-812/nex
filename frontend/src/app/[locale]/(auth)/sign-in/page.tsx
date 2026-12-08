import { getTranslations, setRequestLocale } from "next-intl/server";

// TODO(auth): form posts to the BFF (/api/auth/...), which calls the backend
// and sets HttpOnly cookies. Tokens never reach client JS.
export default async function SignInPage({
  params,
}: PageProps<"/[locale]/sign-in">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations({ locale, namespace: "auth" });
  return (
    <main className="mx-auto w-full max-w-sm flex-1 px-4 py-16">
      <h1 className="text-2xl font-bold">{t("signIn")}</h1>
    </main>
  );
}
