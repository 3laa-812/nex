import { getTranslations } from "next-intl/server";
import { Link } from "@/shared/i18n/navigation";
import { knownRoles } from "@/shared/auth/roles";
import type { Me } from "@/shared/auth/session";
import { SignOutButton } from "./sign-out-button";

type Item = { href: string; label: string };

/**
 * The smallest honest version of the shell nav: only the destinations this
 * user's roles can actually open, plus who you are and how to leave. The full
 * shell (bottom tabs, sidebar) is slice 2 work; this ships with the guard.
 */
export async function SessionNav({ me, locale }: { me: Me; locale: string }) {
  const t = await getTranslations({ locale, namespace: "auth" });
  const roles = knownRoles(me.roles);

  const items: Item[] = [];
  if (roles.includes("admin")) items.push({ href: "/admin", label: t("navAdmin") });
  if (roles.includes("mentor")) items.push({ href: "/mentor", label: t("navMentor") });
  // The review queue route arrives in slice 6; until then a reviewer is a
  // student with an extra permission and gets no nav item.
  items.push({ href: "/home", label: t("navHome") });

  return (
    <header className="border-b border-line">
      <div className="mx-auto flex w-full max-w-5xl flex-wrap items-center justify-between gap-3 px-4 py-3">
        <nav aria-label={t("navLabel")} className="flex flex-wrap items-center gap-4 text-sm">
          {items.map((item) => (
            <Link key={item.href} href={item.href} className="text-muted hover:text-ink">
              {item.label}
            </Link>
          ))}
        </nav>
        <div className="flex items-center gap-3">
          <span className="text-sm text-muted">{me.displayName}</span>
          <SignOutButton label={t("signOut")} />
        </div>
      </div>
    </header>
  );
}
