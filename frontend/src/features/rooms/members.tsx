"use client";

import { useCallback } from "react";
import { useTranslations } from "next-intl";
import { muteMember, removeMember, type RoomMember } from "@/shared/api/rooms";
import { useMutation } from "@/shared/lib/use-mutation";
import { Button, Card, Chip, ConfirmButton, List, ListItem, WriteError } from "@/shared/ui";

type Props = {
  roomId: string;
  meId: string;
  host: boolean;
  members: RoomMember[] | null;
  failed: boolean;
  onChange: () => void;
};

/** Who holds a seat. The API does not say who is online, so neither does this. */
export function Members({ roomId, meId, host, members, failed, onChange }: Props) {
  const t = useTranslations("rooms");
  return (
    <Card>
      <div className="grid gap-3">
        <h2 className="m-0 text-lg font-bold">{t("members")}</h2>
        {failed && (
          <div className="flex flex-wrap items-center gap-3">
            <p className="nex-error" role="alert">
              {t("membersError")}
            </p>
            <Button size="sm" variant="text" onClick={onChange}>
              {t("retry")}
            </Button>
          </div>
        )}
        {members && (
          <List>
            {members.map((member) => (
              <ListItem
                key={member.userId}
                title={member.displayName || t("member", { tag: member.userId.slice(-4) })}
                meta={
                  [member.userId === meId && t("you"), member.muted && t("muted")].filter(Boolean).join(" · ") ||
                  undefined
                }
                trailing={
                  member.role === "host" ? (
                    <Chip>{t("host")}</Chip>
                  ) : host ? (
                    <Moderation roomId={roomId} member={member} onChange={onChange} />
                  ) : undefined
                }
              />
            ))}
          </List>
        )}
      </div>
    </Card>
  );
}

function Moderation({ roomId, member, onChange }: { roomId: string; member: RoomMember; onChange: () => void }) {
  const t = useTranslations("rooms");
  const { userId } = member;
  const mute = useMutation(useCallback((next: boolean) => muteMember(roomId, userId, next), [roomId, userId]));
  const remove = useMutation(useCallback((id: string) => removeMember(roomId, id), [roomId]));
  return (
    <div className="flex flex-wrap items-start gap-3">
      <Button
        size="sm"
        variant="text"
        loading={mute.pending}
        onClick={async () => {
          const result = await mute.run(!member.muted);
          if (result?.ok) onChange();
        }}
      >
        {t(member.muted ? "unmute" : "mute")}
      </Button>
      <ConfirmButton
        label={t("remove")}
        confirmLabel={t("removeConfirm")}
        dismissLabel={t("cancel")}
        warning={t("removeWarning")}
        pending={remove.pending}
        onConfirm={async () => {
          const result = await remove.run(userId);
          if (result?.ok) onChange();
        }}
      />
      <WriteError failure={mute.failure ?? remove.failure} code={mute.code ?? remove.code} />
    </div>
  );
}
