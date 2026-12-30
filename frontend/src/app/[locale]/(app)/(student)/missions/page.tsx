import { MissionCatalogue } from "@/features/mission/pages";
import { filtersFrom } from "@/features/mission/model";

export const instant = false;

export default async function Page({
  searchParams,
}: {
  searchParams: Promise<Record<string, string | string[] | undefined>>;
}) {
  return <MissionCatalogue filters={filtersFrom(await searchParams)} />;
}
