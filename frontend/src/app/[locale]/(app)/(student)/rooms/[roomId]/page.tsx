import { RoomPage } from "@/features/rooms/pages";

export const instant = false;

export default async function Page({
  params,
  searchParams,
}: {
  params: Promise<{ roomId: string }>;
  searchParams: Promise<{ code?: string }>;
}) {
  const { roomId } = await params;
  const { code } = await searchParams;
  return <RoomPage roomId={roomId} code={code} />;
}
