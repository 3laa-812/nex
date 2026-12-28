import { getLocale } from "next-intl/server";
import { SiteHeader } from "@/features/site-header/site-header";
import { requireSession } from "@/shared/auth/guards";

export const instant = false;

// Onboarding is a focused flow: a session is required, app navigation is not shown.
export default async function OnboardingLayout({ children }: { children: React.ReactNode }) {
  const locale = await getLocale();
  await requireSession(locale);
  return (
    <>
      <SiteHeader locale={locale} />
      <div id="main" tabIndex={-1} className="flex-1">
        {children}
      </div>
    </>
  );
}
