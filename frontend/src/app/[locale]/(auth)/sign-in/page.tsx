import { getTranslations, setRequestLocale } from "next-intl/server";
import { Card } from "@/shared/ui";
import { GoogleSignIn, SilentRefresh, type SignInLabels } from "@/features/auth";
import { safeReturnTo } from "@/shared/auth/roles";
import type { AuthErrorCode } from "@/shared/auth/errors";

// Auth-gated: the session is read before anything renders, so this segment
// is allowed to block instead of being prerendered (Next 16 cacheComponents).
export const instant = false;

/**
 * Sign-in. Google is the only identity provider the contract accepts
 * (POST /v1/auth/exchange, provider: google), so there is no password form and
 * no code screen here — inventing one would be a screen the backend cannot
 * serve.
 */
export default async function SignInPage({
  params,
  searchParams,
}: {
  params: Promise<{ locale: string }>;
  searchParams: Promise<Record<string, string | string[] | undefined>>;
}) {
  const { locale } = await params;
  const query = await searchParams;
  setRequestLocale(locale);

  const t = await getTranslations({ locale, namespace: "auth" });
  const rawReturnTo = typeof query.returnTo === "string" ? query.returnTo : null;
  const returnTo = safeReturnTo(rawReturnTo, locale);

  const labels: SignInLabels = {
    button: t("continueWithGoogle"),
    working: t("working"),
    retry: t("retry"),
    unconfiguredTitle: t("unconfiguredTitle"),
    unconfiguredBody: t("unconfiguredBody"),
    errors: {
      invalid_request: t("errors.invalid_request"),
      provider_rejected: t("errors.provider_rejected"),
      account_suspended: t("errors.account_suspended"),
      rate_limited: t("errors.rate_limited"),
      unavailable: t("errors.unavailable"),
      not_signed_in: t("errors.not_signed_in"),
      origin_mismatch: t("errors.origin_mismatch"),
      network: t("errors.network"),
    } satisfies Record<AuthErrorCode, string>,
  };

  return (
    <main id="main" className="mx-auto w-full max-w-sm flex-1 px-4 py-16">
      <h1 className="text-2xl font-bold">{t("signIn")}</h1>
      <p className="mt-3 text-muted">{t("lead")}</p>
      <div className="mt-8">
        <Card>
          <GoogleSignIn
            clientId={process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID ?? ""}
            locale={locale}
            returnTo={returnTo}
            labels={labels}
          />
        </Card>
      </div>
      <SilentRefresh fallback={returnTo ?? `/${locale}/home`} />
    </main>
  );
}
