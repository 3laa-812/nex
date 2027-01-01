import { getLocale, getTranslations } from "next-intl/server";
import { readSession } from "@/shared/api/read.server";
import { getMe } from "@/shared/auth/server";
import { Link } from "@/shared/i18n/navigation";
import { formatDayTime } from "@/shared/lib/timezone";
import { Card, Chip, EmptyState, List, ListItem, PageHeader, PageShell, RetryState } from "@/shared/ui";
import { MarkAllRead } from "./actions";
import { notificationHref, notificationKind, type NotificationPage } from "./model";

export async function NotificationInbox({ cursor }: { cursor?: string }) {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "notifications" });
  const me = await getMe();
  if (!me) return null;

  const query = new URLSearchParams({ limit: "30" });
  if (cursor) query.set("cursor", cursor);
  const page = await readSession<NotificationPage>(`/v1/notifications?${query}`);

  if (page.kind !== "ok") {
    return (
      <PageShell narrow>
        <RetryState title={t("errorTitle")} text={t("errorText")} action={t("retry")} />
      </PageShell>
    );
  }

  const { items, nextCursor } = page.value;
  const unread = items.some((item) => !item.read);
  // Only the newest page may move the read cursor: its first row covers the rest.
  const newest = cursor || !items.length ? null : Math.max(...items.map((item) => item.seq));

  return (
    <PageShell narrow>
      <PageHeader title={t("title")} summary={t("summary")} />
      {newest !== null && unread && <MarkAllRead upToSeq={newest} />}
      {items.length === 0 ? (
        <EmptyState title={t("emptyTitle")} text={t("emptyText")} />
      ) : (
        <Card>
          <List>
            {items.map((item) => {
              const href = notificationHref(item, me.id);
              const title = t(`kind.${notificationKind(item.type)}`);
              return (
                <ListItem
                  key={item.id}
                  title={
                    href ? (
                      <Link href={href} className="underline underline-offset-4">
                        {title}
                      </Link>
                    ) : (
                      title
                    )
                  }
                  meta={formatDayTime(item.createdAt, locale, me.timezone)}
                  trailing={item.read ? undefined : <Chip tone="sun">{t("new")}</Chip>}
                />
              );
            })}
          </List>
        </Card>
      )}
      <nav className="flex flex-wrap gap-4">
        {cursor && (
          <Link href="/notifications">
            {t("newest")}
          </Link>
        )}
        {nextCursor && (
          <Link href={`/notifications?cursor=${encodeURIComponent(nextCursor)}`}>
            {t("older")}
          </Link>
        )}
      </nav>
    </PageShell>
  );
}
