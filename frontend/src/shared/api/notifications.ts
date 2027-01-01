import { api } from "./client";
import { send } from "./result";
import type { components } from "./schema";

export type NotificationPreference = components["schemas"]["NotificationPreference"];

/** Null when the count cannot be read: a badge is never worth an error. */
export async function fetchUnreadCount(): Promise<number | null> {
  try {
    const { data } = await api.GET("/v1/me/bootstrap");
    return data?.unreadCount ?? null;
  } catch {
    return null;
  }
}

export const markReadUpTo = (upToSeq: number) =>
  send(() => api.POST("/v1/notifications/read", { body: { upToSeq } }));

/** Replaces every stored preference; there is no partial update. */
export const putNotificationPreferences = (items: NotificationPreference[]) =>
  send(() => api.PUT("/v1/me/notification-preferences", { body: { items } }));
