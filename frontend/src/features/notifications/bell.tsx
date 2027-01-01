"use client";

import { useTranslations } from "next-intl";
import { BellLink } from "@/shared/ui";
import { badgeText } from "./model";
import { useUnreadCount } from "./unread";

export function NotificationBell() {
  const t = useTranslations("notifications");
  const unread = useUnreadCount();
  return (
    <BellLink
      href="/notifications"
      label={unread ? t("bellUnread", { count: unread }) : t("title")}
      badge={unread ? badgeText(unread) : undefined}
    />
  );
}
