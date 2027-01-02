"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslations } from "next-intl";
import { joinRoom, listMessages, type RoomMessage } from "@/shared/api/rooms";
import { Banner, Button, Card, ChatLog, ChatMessage, Input } from "@/shared/ui";
import { Members } from "./members";
import { chatFrame, fitsFrame, mergeMessages, type Frame } from "./protocol";
import { openRoomSocket, type ConnectionStatus } from "./socket";
import { TimerPanel } from "./timer-panel";
import { useMembers } from "./use-members";
import { useRoomTimer } from "./use-room-timer";

const FINAL = new Set(["forbidden", "invalid", "conflict"]);

type Props = {
  roomId: string;
  meId: string;
  hostId: string | null;
  wsUrl: string;
  inviteCode?: string;
  /** From the join that let us in. */
  ticket: string;
  lastSeq: number;
  /** Seats changed: the server-rendered count is stale. */
  onMembersChange: () => void;
};

export function LiveRoom({ roomId, meId, hostId, wsUrl, inviteCode, ticket, lastSeq, onMembersChange }: Props) {
  const t = useTranslations("rooms");
  const [status, setStatus] = useState<ConnectionStatus>("connecting");
  const [messages, setMessages] = useState<RoomMessage[]>([]);
  const [draft, setDraft] = useState("");
  const [notice, setNotice] = useState<"muted" | "tooFast" | "tooLong" | "notSent" | null>(null);
  const { timer, myGoal, changeTimer, syncTimer } = useRoomTimer(roomId, meId);
  const { members, failed, reload } = useMembers(roomId);
  const socket = useRef<ReturnType<typeof openRoomSocket> | null>(null);
  const newest = useRef(Math.max(0, lastSeq - 100));
  const firstTicket = useRef<string | null>(ticket);
  const sent = useRef<{ clientId: string; body: string } | null>(null);
  const membersChanged = useRef(onMembersChange);
  useEffect(() => {
    membersChanged.current = onMembersChange;
  });

  const add = useCallback((incoming: RoomMessage[]) => {
    for (const message of incoming) {
      newest.current = Math.max(newest.current, message.seq);
      if (message.clientId === sent.current?.clientId) sent.current = null;
    }
    setMessages((current) => mergeMessages(current, incoming));
  }, []);

  useEffect(() => {
    const onFrame = (frame: Frame) => {
      if (frame.t === "event") add([frame.message]);
      else if (frame.t === "presence") {
        void reload();
        membersChanged.current();
      }
      else if (frame.t === "timer") {
        const offsetMs = Date.parse(frame.serverNow) - Date.now() || 0;
        changeTimer({ timer: frame.timer, offsetMs });
      } else if (frame.t === "error" && (frame.code === "removed" || frame.code === "room_closed")) {
        // This room is over for us, so reconnecting would only be refused.
        socket.current?.close();
        setStatus("closed");
        membersChanged.current();
      } else if (frame.t === "error") {
        // The refused text goes back in the box, unless something new was typed.
        const lost = sent.current?.body;
        sent.current = null;
        if (lost) setDraft((current) => current || lost);
        setNotice(frame.code === "forbidden" ? "muted" : frame.code === "rate_limited" ? "tooFast" : "notSent");
      }
    };
    const room = openRoomSocket({
      url: wsUrl,
      roomId,
      lastSeq: () => newest.current,
      onFrame,
      onStatus: (next) => {
        setStatus(next);
        // Whatever changed while we were away is read again.
        if (next === "live") {
          void syncTimer();
          void reload();
        }
      },
      getTicket: async () => {
        const first = firstTicket.current;
        firstTicket.current = null;
        if (first) return { ok: true, ticket: first };
        const joined = await joinRoom(roomId, inviteCode);
        return joined.ok
          ? { ok: true, ticket: joined.value.wsTicket }
          : { ok: false, final: FINAL.has(joined.reason) };
      },
    });
    socket.current = room;
    void listMessages(roomId, newest.current).then((result) => {
      if (result.ok) add(result.value.items);
    });
    return () => {
      socket.current = null;
      room.close();
    };
  }, [roomId, wsUrl, inviteCode, add, changeTimer, syncTimer, reload]);

  function post(event: React.FormEvent) {
    event.preventDefault();
    const body = draft.trim();
    if (!body) return;
    const clientId = crypto.randomUUID();
    const frame = chatFrame(roomId, body, clientId);
    if (!fitsFrame(frame)) return setNotice("tooLong");
    if (!socket.current?.send(frame)) return setNotice("notSent");
    sent.current = { clientId, body };
    setDraft("");
    setNotice(null);
  }

  const host = hostId === meId;
  const names = new Map(members?.map((member) => [member.userId, member.displayName]));
  // Someone who has left keeps a stable tag instead of a name.
  const authorName = (id: string) =>
    id === meId ? t("you") : names.get(id) || (id === hostId ? t("host") : t("member", { tag: id.slice(-4) }));

  return (
    <>
      {status !== "live" && <Banner tone={status === "closed" ? "danger" : "warning"}>{t(`status.${status}`)}</Banner>}
      <TimerPanel roomId={roomId} host={host} value={timer} myGoal={myGoal} onChange={changeTimer} />
      <Card>
        <div className="grid gap-4">
          <h2 className="m-0 text-lg font-bold">{t("chat")}</h2>
          <ChatLog label={t("chat")} count={messages.length}>
            {messages.length === 0 && <p className="m-0 text-muted">{t("noMessages")}</p>}
            {messages.map((message) => (
              <ChatMessage
                key={message.id}
                author={authorName(message.authorId)}
                mine={message.authorId === meId}
              >
                {message.body}
              </ChatMessage>
            ))}
          </ChatLog>
          <form className="grid justify-items-start gap-3" onSubmit={post}>
            <div className="justify-self-stretch">
              <Input
                label={t("message")}
                maxLength={2000}
                autoComplete="off"
                value={draft}
                onChange={(e) => setDraft(e.target.value)}
              />
            </div>
            <Button type="submit" size="sm" disabled={!draft.trim() || status !== "live"}>
              {t("send")}
            </Button>
            {notice && (
              <p className="nex-error" role="alert">
                {t(`notice.${notice}`)}
              </p>
            )}
          </form>
        </div>
      </Card>
      <Members
        roomId={roomId}
        meId={meId}
        host={host}
        members={members}
        failed={failed}
        onChange={() => {
          void reload();
          onMembersChange();
        }}
      />
    </>
  );
}
