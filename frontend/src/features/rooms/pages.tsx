import { notFound } from "next/navigation";
import { getLocale, getTranslations } from "next-intl/server";
import { readSession } from "@/shared/api/read.server";
import type { Room } from "@/shared/api/rooms";
import type { components } from "@/shared/api/schema";
import { getMe } from "@/shared/auth/server";
import { env } from "@/shared/config/env";
import { Link } from "@/shared/i18n/navigation";
import { Card, EmptyState, FilterChips, List, ListItem, PageHeader, PageShell, RetryState } from "@/shared/ui";
import { CreateRoomForm, RecentRooms } from "./directory";
import { ROOM_KINDS } from "./kinds";
import { RoomView } from "./room-view";

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export async function RoomDirectory({ kind, cursor }: { kind?: string; cursor?: string }) {
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "rooms" });
  const active = ROOM_KINDS.find((item) => item === kind);

  const query = new URLSearchParams({ limit: "20" });
  if (active) query.set("kind", active);
  if (cursor) query.set("cursor", cursor);
  const rooms = await readSession<components["schemas"]["RoomListResponse"]>(`/v1/rooms?${query}`);

  const olderQuery = new URLSearchParams(active ? { kind: active } : {});
  if (rooms.kind === "ok" && rooms.value.nextCursor) olderQuery.set("cursor", rooms.value.nextCursor);

  return (
    <PageShell narrow>
      <PageHeader title={t("title")} summary={t("summary")} />
      <RecentRooms />
      <FilterChips
        label={t("kindLabel")}
        items={[
          { href: "/rooms", label: t("all"), current: !active },
          ...ROOM_KINDS.map((value) => ({
            href: `/rooms?kind=${value}`,
            label: t(`kind.${value}`),
            current: active === value,
          })),
        ]}
      />
      {rooms.kind !== "ok" ? (
        <RetryState title={t("errorTitle")} text={t("errorText")} action={t("retry")} />
      ) : rooms.value.items.length === 0 ? (
        <EmptyState title={t("emptyTitle")} text={t("emptyText")} />
      ) : (
        <Card>
          <List>
            {rooms.value.items.map((room) => (
              <ListItem
                key={room.id}
                title={
                  <Link href={`/rooms/${room.id}`} className="underline underline-offset-4">
                    {room.title}
                  </Link>
                }
                meta={`${t(`kind.${room.kind}`)} · ${t("seats", { count: room.memberCount, capacity: room.capacity })}`}
              />
            ))}
          </List>
        </Card>
      )}
      {rooms.kind === "ok" && rooms.value.nextCursor && <Link href={`/rooms?${olderQuery}`}>{t("more")}</Link>}
      <CreateRoomForm />
    </PageShell>
  );
}

export async function RoomPage({ roomId, code }: { roomId: string; code?: string }) {
  if (!UUID.test(roomId)) notFound();
  const locale = await getLocale();
  const t = await getTranslations({ locale, namespace: "rooms" });
  const me = await getMe();
  if (!me) return null;
  const room = await readSession<Room>(`/v1/rooms/${roomId}`);

  // An invite room is "missing" to anyone who has not joined it yet.
  if (room.kind === "missing" && !code) notFound();
  if (room.kind === "error" || room.kind === "forbidden") {
    return (
      <PageShell narrow>
        <RetryState title={t("errorTitle")} text={t("errorText")} action={t("retry")} />
      </PageShell>
    );
  }

  return (
    <PageShell narrow>
      <Link href="/rooms">{t("back")}</Link>
      <RoomView
        key={roomId}
        roomId={roomId}
        room={room.kind === "ok" ? room.value : null}
        meId={me.id}
        wsUrl={env.NEX_WS_URL}
        inviteCode={code}
      />
    </PageShell>
  );
}
