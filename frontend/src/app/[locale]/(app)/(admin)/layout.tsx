import { getLocale } from "next-intl/server";
import { requireRoles } from "@/shared/auth/guards";
import { AREA_ROLES } from "@/shared/auth/roles";

export const instant = false;

export default async function AdminLayout({ children }: { children: React.ReactNode }) {
  const locale = await getLocale();
  await requireRoles(locale, AREA_ROLES.admin);
  return children;
}
