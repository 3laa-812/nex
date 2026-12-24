import type { ReactNode } from "react";
import { SessionNav } from "@/features/auth";
import { requireRoles } from "@/shared/auth/session";

// Auth-gated: the session is read before anything renders, so this segment
// is allowed to block instead of being prerendered (Next 16 cacheComponents).
export const instant = false;

export default async function MentorLayout({
  children,
  params,
}: {
  children: ReactNode;
  params: Promise<{ locale: string }>;
}) {
  const { locale } = await params;
  const me = await requireRoles(locale, ["mentor"]);
  return (
    <>
      <SessionNav me={me} locale={locale} />
      {children}
    </>
  );
}
