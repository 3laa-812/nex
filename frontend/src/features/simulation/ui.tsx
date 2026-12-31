import type { ReactNode } from "react";
import { getTranslations } from "next-intl/server";
import { Link } from "@/shared/i18n/navigation";
import { Button, Card, Icon, PageHeader, PageShell, RetryState, Skeleton } from "@/shared/ui";

export const PageFrame = PageShell;

export const PageTitle = PageHeader;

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

export async function ReadFailure() {
  const t = await getTranslations("simulation");
  return <RetryState title={t("requestFailed")} text={t("requestFailedHint")} action={t("retry")} />;
}

export async function SimulationLoading() {
  const t = await getTranslations("simulation");
  return (
    <PageFrame>
      <Skeleton label={t("loading")} lines={4} />
    </PageFrame>
  );
}
