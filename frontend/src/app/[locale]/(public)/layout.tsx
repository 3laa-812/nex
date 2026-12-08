import { SiteHeader } from "@/features/site-header/site-header";

export default async function PublicLayout({ children, params }: LayoutProps<"/[locale]">) {
  const { locale } = await params;
  return (
    <>
      <SiteHeader locale={locale} />
      <main id="main" className="flex flex-1 flex-col">
        {children}
      </main>
    </>
  );
}
