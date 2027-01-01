"use client";

import { useQuery } from "@tanstack/react-query";
import { fetchUnreadCount } from "@/shared/api/notifications";

export const UNREAD_KEY = ["notifications", "unread"] as const;

/** Polls while the tab is visible; the shell never re-renders on navigation. */
export function useUnreadCount(): number {
  const { data } = useQuery({
    queryKey: UNREAD_KEY,
    queryFn: fetchUnreadCount,
    refetchInterval: 60_000,
    refetchOnWindowFocus: true,
  });
  return data ?? 0;
}
