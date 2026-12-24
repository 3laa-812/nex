import type { ReactNode } from "react";
import { SessionNav } from "@/features/auth";
import { requireSession } from "@/shared/auth/session";

// Auth-gated: the session is read before anything renders, so this segment
// is allowed to block instead of being prerendered (Next 16 cacheComponents).
export const instant = false;

// Every account starts as a student, so this group asks for a session, not a
// role. Role-specific groups (mentor, admin, reviewer) ask for the role.
export default async function StudentLayout({
  children,
  params,
}: {
  children: ReactNode;
  params: Promise<{ locale: string }>;
}) {
  const { locale } = await params;
  const me = await requireSession(locale);
  return (
    <>
      <SessionNav me={me} locale={locale} />
      {children}
    </>
  );
}
