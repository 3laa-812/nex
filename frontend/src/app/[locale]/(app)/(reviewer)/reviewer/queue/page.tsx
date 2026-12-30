import { ReviewerQueue } from "@/features/review/pages";
import { queueStateFrom } from "@/features/review/data.server";

export const instant = false;

export default async function Page({
  searchParams,
}: {
  searchParams: Promise<Record<string, string | string[] | undefined>>;
}) {
  const params = await searchParams;
  return <ReviewerQueue state={queueStateFrom(params.state)} />;
}
