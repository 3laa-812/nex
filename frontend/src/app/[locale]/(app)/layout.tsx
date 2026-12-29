import { getLocale } from "next-intl/server";
import { AppShell } from "@/features/app-shell/app-shell";
import { requireSession } from "@/shared/auth/guards";

export const instant = false;

// One shell for every signed-in area, so it stays mounted while the user moves
// between them. Role-specific groups below add their own guard.
export default async function AppLayout({ children }: { children: React.ReactNode }) {
  const locale = await getLocale();
  const me = await requireSession(locale);
  return (
    <AppShell locale={locale} me={me}>
      {children}
    </AppShell>
  );
}
