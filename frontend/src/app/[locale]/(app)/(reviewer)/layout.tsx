import { getLocale } from "next-intl/server";
import { requireRoles } from "@/shared/auth/guards";
import { AREA_ROLES } from "@/shared/auth/roles";

export const instant = false;

// `reviewer` is a role in the contract, so the guard is real. No page lives in
// this group yet; the review queue ships with the reviewer workspace slice.
export default async function ReviewerLayout({ children }: { children: React.ReactNode }) {
  const locale = await getLocale();
  await requireRoles(locale, AREA_ROLES.reviewer);
  return children;
}
