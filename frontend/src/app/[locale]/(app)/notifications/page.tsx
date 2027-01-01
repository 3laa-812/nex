import { NotificationInbox } from "@/features/notifications/pages";

export const instant = false;

export default async function Page({ searchParams }: { searchParams: Promise<{ cursor?: string }> }) {
  const { cursor } = await searchParams;
  return <NotificationInbox cursor={cursor} />;
}
