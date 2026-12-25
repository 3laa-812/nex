import { getLocale } from "next-intl/server";
import { SiteHeader } from "@/features/site-header/site-header";
import { requireRoles } from "@/shared/auth/guards";

export const instant = false;

// `reviewer` is a role in the contract, so the guard is real. No page lives in
// this group yet; the review queue ships with the reviewer workspace slice.
export default async function ReviewerLayout({ children }: { children: React.ReactNode }) {
  const locale = await getLocale();
  await requireRoles(locale, ["reviewer", "admin"]);
  return (
    <>
      <SiteHeader locale={locale} />
      <div id="main" className="flex-1">
        {children}
      </div>
    </>
  );
}
