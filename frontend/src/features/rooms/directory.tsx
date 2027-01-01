"use client";

import { useCallback, useState, useSyncExternalStore } from "react";
import { useTranslations } from "next-intl";
import { createRoom, type CreateRoom, type RoomKind } from "@/shared/api/rooms";
import { Link, useRouter } from "@/shared/i18n/navigation";
import { useMutation } from "@/shared/lib/use-mutation";
import { Button, Card, ChoiceGroup, Input, List, ListItem, Select, WriteError } from "@/shared/ui";
import { ROOM_KINDS } from "./kinds";
import { readRecent, recentRaw, rememberRoom } from "./storage";

const noChanges = () => () => {};

export function RecentRooms() {
  const t = useTranslations("rooms");
  const raw = useSyncExternalStore(noChanges, recentRaw, () => null);
  const rooms = readRecent(raw);
  if (!rooms.length) return null;
  return (
    <Card>
      <h2 className="m-0 text-lg font-bold">{t("recent")}</h2>
      <List>
        {rooms.map((room) => (
          <ListItem
            key={room.id}
            title={
              <Link href={`/rooms/${room.id}`} className="underline underline-offset-4">
                {room.title}
              </Link>
            }
          />
        ))}
      </List>
    </Card>
  );
}

export function CreateRoomForm() {
  const t = useTranslations("rooms");
  const router = useRouter();
  const [title, setTitle] = useState("");
  const [kind, setKind] = useState<RoomKind>("focus");
  const [capacity, setCapacity] = useState("8");
  const [visibility, setVisibility] = useState<"public" | "invite">("public");
  const create = useMutation(useCallback((body: CreateRoom) => createRoom(body), []));

  return (
    <Card>
      <form
        className="grid gap-4"
        onSubmit={async (event) => {
          event.preventDefault();
          const result = await create.run({
            title: title.trim(),
            kind,
            capacity: Number(capacity),
            visibility,
          });
          if (!result?.ok) return;
          rememberRoom({ id: result.value.id, title: result.value.title });
          router.push(`/rooms/${result.value.id}`);
        }}
      >
        <h2 className="m-0 text-lg font-bold">{t("createTitle")}</h2>
        <Input label={t("name")} required maxLength={120} value={title} onChange={(e) => setTitle(e.target.value)} />
        <Select
          label={t("kindLabel")}
          value={kind}
          onChange={(e) => setKind(e.target.value as RoomKind)}
          options={ROOM_KINDS.map((value) => ({ value, label: t(`kind.${value}`) }))}
        />
        <Input
          label={t("capacity")}
          type="number"
          ltrData
          required
          min={2}
          max={50}
          value={capacity}
          onChange={(e) => setCapacity(e.target.value)}
        />
        <ChoiceGroup
          legend={t("who")}
          value={visibility}
          onChange={setVisibility}
          options={(["public", "invite"] as const).map((value) => ({ value, label: t(`visibility.${value}`) }))}
        />
        <div className="grid justify-items-start gap-2">
          <Button type="submit" loading={create.pending} disabled={!title.trim()}>
            {t("create")}
          </Button>
          <WriteError failure={create.failure} code={create.code} />
        </div>
      </form>
    </Card>
  );
}
