import { RoomDirectory } from "@/features/rooms/pages";

export const instant = false;

export default async function Page({ searchParams }: { searchParams: Promise<{ kind?: string; cursor?: string }> }) {
  const { kind, cursor } = await searchParams;
  return <RoomDirectory kind={kind} cursor={cursor} />;
}
