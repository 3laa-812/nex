import { getLocale } from "next-intl/server";
import { SiteHeader } from "@/features/site-header/site-header";
import { requireSession } from "@/shared/auth/guards";

export const instant = false;

export default async function StudentLayout({ children }: { children: React.ReactNode }) {
  const locale = await getLocale();
  // Every account starts as a student, so this group asks for a session, not a
  // role. Role-specific groups (mentor, reviewer, admin) ask for the role.
  await requireSession(locale);
  return (
    <>
      <SiteHeader locale={locale} />
      <div id="main" className="flex-1">
        {children}
      </div>
    </>
  );
}
