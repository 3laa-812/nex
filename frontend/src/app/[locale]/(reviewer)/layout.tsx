import type { ReactNode } from "react";
import { SessionNav } from "@/features/auth";
import { requireRoles } from "@/shared/auth/session";

// Auth-gated: the session is read before anything renders, so this segment
// is allowed to block instead of being prerendered (Next 16 cacheComponents).
export const instant = false;

// `reviewer` is a role in the contract (Role enum), so the guard is real. How a
// user is granted it is still undocumented — see the slice-6 note in
// docs/FE/build-plan.md. No page lives in this group until slice 6.
export default async function ReviewerLayout({
  children,
  params,
}: {
  children: ReactNode;
  params: Promise<{ locale: string }>;
}) {
  const { locale } = await params;
  const me = await requireRoles(locale, ["reviewer"]);
  return (
    <>
      <SessionNav me={me} locale={locale} />
      {children}
    </>
  );
}
