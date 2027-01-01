"use client";

import { useCallback, useState } from "react";
import { useLocale, useTranslations } from "next-intl";
import { closeRoom, joinRoom, leaveRoom, type Room } from "@/shared/api/rooms";
import { useRouter } from "@/shared/i18n/navigation";
import { useMutation } from "@/shared/lib/use-mutation";
import { Banner, Button, Card, Chip, ConfirmButton, CopyLink, PageHeader, WriteError } from "@/shared/ui";
import { LiveRoom } from "./live";
import { forgetRoom, rememberRoom } from "./storage";

/**
 * The join gate, then the live room. `room` is null for an invite room the
 * reader has not joined yet: the API hides it from them until they do.
 */
export function RoomView({
  roomId,
  room,
  meId,
  wsUrl,
  inviteCode,
}: {
  roomId: string;
  room: Room | null;
  meId: string;
  wsUrl: string;
  inviteCode?: string;
}) {
  const t = useTranslations("rooms");
  const locale = useLocale();
  const router = useRouter();
  const [entry, setEntry] = useState<{ ticket: string; lastSeq: number } | null>(null);
  const join = useMutation(useCallback((id: string) => joinRoom(id, inviteCode), [inviteCode]));
  const leave = useMutation(useCallback((id: string) => leaveRoom(id), []));
  const close = useMutation(useCallback((id: string) => closeRoom(id), []));
  const refresh = useCallback(() => router.refresh(), [router]);

  const title = room?.title ?? t("inviteTitle");
  const host = room?.ownerId === meId;
  const closed = room?.status === "closed";

  async function enter() {
    const result = await join.run(roomId);
    if (!result?.ok) return;
    setEntry({ ticket: result.value.wsTicket, lastSeq: result.value.lastSeq });
    if (room) rememberRoom({ id: roomId, title: room.title });
    router.refresh();
  }

  async function exit(run: (id: string) => Promise<{ ok: boolean } | null>) {
    const result = await run(roomId);
    if (!result?.ok) return;
    forgetRoom(roomId);
    router.push("/rooms");
  }

  return (
    <>
      <PageHeader eyebrow={room ? t(`kind.${room.kind}`) : undefined} title={<bdi>{title}</bdi>}>
        {room && (
          <div className="flex flex-wrap gap-2">
            <Chip>{t("seats", { count: room.memberCount, capacity: room.capacity })}</Chip>
            <Chip>{t(`visibility.${room.visibility}`)}</Chip>
          </div>
        )}
      </PageHeader>

      {closed ? (
        <Banner>{t("closed")}</Banner>
      ) : entry ? (
        <LiveRoom
          roomId={roomId}
          meId={meId}
          hostId={room?.ownerId ?? null}
          wsUrl={wsUrl}
          inviteCode={inviteCode}
          ticket={entry.ticket}
          lastSeq={entry.lastSeq}
          onMembersChange={refresh}
        />
      ) : (
        <Card>
          <div className="grid justify-items-start gap-3">
            <p className="m-0 text-muted">{t("joinHelp")}</p>
            <Button loading={join.pending} onClick={enter}>
              {t("join")}
            </Button>
            {join.failure === "forbidden" ? (
              <p className="nex-error" role="alert">
                {t("needInvite")}
              </p>
            ) : (
              <WriteError failure={join.failure} code={join.code} />
            )}
          </div>
        </Card>
      )}

      {entry && room && !closed && (
        <Card>
          <div className="grid gap-4">
            {room.inviteCode ? (
              <CopyLink
                label={t("inviteLink")}
                help={t("inviteHelp")}
                path={`/${locale}/rooms/${room.id}?code=${encodeURIComponent(room.inviteCode)}`}
                copyLabel={t("copyLink")}
                copiedLabel={t("copied")}
              />
            ) : (
              <CopyLink
                label={t("roomLink")}
                path={`/${locale}/rooms/${room.id}`}
                copyLabel={t("copyLink")}
                copiedLabel={t("copied")}
              />
            )}
            <div className="grid justify-items-start gap-2">
              {host ? (
                <ConfirmButton
                  label={t("closeRoom")}
                  confirmLabel={t("closeConfirm")}
                  dismissLabel={t("cancel")}
                  warning={t("closeWarning")}
                  pending={close.pending}
                  onConfirm={() => exit(close.run)}
                />
              ) : (
                <Button size="sm" variant="secondary" loading={leave.pending} onClick={() => exit(leave.run)}>
                  {t("leave")}
                </Button>
              )}
              <WriteError failure={leave.failure ?? close.failure} code={leave.code ?? close.code} />
            </div>
          </div>
        </Card>
      )}
    </>
  );
}
