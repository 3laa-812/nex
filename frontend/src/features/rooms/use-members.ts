"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { listMembers, type RoomMember } from "@/shared/api/rooms";

/**
 * The member list. Calls made while a read is running collapse into one more
 * read, so a burst of presence changes does not become a burst of requests.
 * A failed read keeps the last good list.
 */
export function useMembers(roomId: string) {
  const [members, setMembers] = useState<RoomMember[] | null>(null);
  const [failed, setFailed] = useState(false);
  const busy = useRef(false);
  const again = useRef(false);

  const reload = useCallback(async () => {
    if (busy.current) {
      again.current = true;
      return;
    }
    busy.current = true;
    do {
      again.current = false;
      const result = await listMembers(roomId);
      setFailed(!result.ok);
      if (result.ok) setMembers(result.value.items);
    } while (again.current);
    busy.current = false;
  }, [roomId]);

  useEffect(() => {
    void Promise.resolve().then(reload);
  }, [reload]);

  return { members, failed, reload };
}
