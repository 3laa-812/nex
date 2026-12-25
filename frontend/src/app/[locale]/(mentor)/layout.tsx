import { getLocale } from "next-intl/server";
import { redirect } from "next/navigation";
import { getMe } from "@/shared/auth/server";
import { SiteHeader } from "@/features/site-header/site-header";

export const instant = false;

export default async function MentorLayout({ children }: { children: React.ReactNode }) {
  const locale = await getLocale();
  const me = await getMe();
  if (!me) redirect(`/${locale}/sign-in`);
  if (!me.roles.includes("mentor") && !me.roles.includes("admin")) redirect(`/${locale}/home`);
  return (
    <>
      <SiteHeader locale={locale} />
      <div id="main" className="flex-1">
        {children}
      </div>
    </>
  );
}
