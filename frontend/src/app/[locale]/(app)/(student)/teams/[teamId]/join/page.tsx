import { getTranslations } from "next-intl/server";
import { JoinTeamButton } from "@/features/mission/actions";
import { isId } from "@/shared/lib/ids";
import { Card, EmptyState, PageHeader, PageShell } from "@/shared/ui";

export const instant = false;

export default async function Page({ params }: { params: Promise<{ teamId: string }> }) {
  const [{ teamId }, t] = await Promise.all([params, getTranslations("mission")]);
  if (!isId(teamId)) {
    return (
      <PageShell narrow>
        <EmptyState title={t("badInvite")} text={t("badInviteHint")} />
      </PageShell>
    );
  }
  return (
    <PageShell narrow>
      <PageHeader eyebrow={t("practice")} title={t("joinTitle")} summary={t("joinIntro")} />
      <Card className="grid gap-3">
        <JoinTeamButton teamId={teamId} />
      </Card>
    </PageShell>
  );
}
