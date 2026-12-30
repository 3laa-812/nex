import type { ReactNode } from "react";
import { getTranslations } from "next-intl/server";
import { Link } from "@/shared/i18n/navigation";
import { Button, Card, ErrorState, Heading, Icon, Skeleton } from "@/shared/ui";

export function PageFrame({ children }: { children: ReactNode }) {
  return (
    <main className="mx-auto grid w-full max-w-5xl gap-8 px-4 py-8 sm:px-8 sm:py-12">
      {children}
    </main>
  );
}

export function PageTitle({
  eyebrow,
  title,
  summary,
}: {
  eyebrow: string;
  title: ReactNode;
  summary?: ReactNode;
}) {
  return (
    <header className="grid max-w-3xl gap-3">
      <p className="font-bold text-accent-text">{eyebrow}</p>
      <Heading>{title}</Heading>
      {summary && <p className="max-w-prose text-lg text-muted">{summary}</p>}
    </header>
  );
}

export function SurfaceNotice({
  title,
  children,
  error = false,
}: {
  title: string;
  children?: ReactNode;
  error?: boolean;
}) {
  return (
    <Card role={error ? "alert" : undefined} className="grid justify-items-start gap-3">
      <h2
        className={
          error
            ? "flex items-center gap-2 text-xl font-bold text-danger"
            : "text-xl font-bold"
        }
      >
        {error && <Icon name="warning" />}
        {title}
      </h2>
      {children}
    </Card>
  );
}

export function PageLink({
  href,
  children,
  back = false,
  primary = false,
}: {
  href: string;
  children: ReactNode;
  back?: boolean;
  primary?: boolean;
}) {
  return (
    <Button size="sm" variant={primary ? "primary" : "secondary"} asChild>
      <Link href={href} prefetch={false} className="w-fit max-w-full">
        {back && <Icon name="back" />}
        {children}
        {!back && <Icon name="arrow" />}
      </Link>
    </Button>
  );
}

export async function ReadFailure({ href }: { href: string }) {
  const t = await getTranslations("simulation");
  return (
    <ErrorState
      title={t("requestFailed")}
      text={t("requestFailedHint")}
      action={
        <Button size="sm" variant="secondary" asChild>
          <a href={href}>{t("retry")}</a>
        </Button>
      }
    />
  );
}

export async function SimulationLoading() {
  const t = await getTranslations("simulation");
  return (
    <PageFrame>
      <Skeleton label={t("loading")} lines={4} />
    </PageFrame>
  );
}
