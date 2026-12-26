import { getLocale } from "next-intl/server";
import { SiteHeader } from "@/features/site-header/site-header";
import { requireRoles } from "@/shared/auth/guards";

export const instant = false;

export default async function AdminLayout({ children }: { children: React.ReactNode }) {
  const locale = await getLocale();
  await requireRoles(locale, ["admin"]);
  return (
    <>
      <SiteHeader locale={locale} />
      <div id="main" className="flex-1">
        {children}
      </div>
    </>
  );
}
