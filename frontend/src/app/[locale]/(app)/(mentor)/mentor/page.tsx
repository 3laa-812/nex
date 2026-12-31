import { SessionList } from "@/features/mentoring/pages";

export const instant = false;

export default async function Page({ searchParams }: { searchParams: Promise<{ cursor?: string }> }) {
  const { cursor } = await searchParams;
  return <SessionList asMentor cursor={cursor} />;
}
