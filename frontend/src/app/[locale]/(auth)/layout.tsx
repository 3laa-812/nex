import { SiteHeader } from "@/features/site-header/site-header";

// The auth pages need the language and theme switches too.
export default async function AuthLayout({ children, params }: LayoutProps<"/[locale]">) {
  const { locale } = await params;
  return (
    <>
      <SiteHeader locale={locale} />
      {children}
    </>
  );
}
