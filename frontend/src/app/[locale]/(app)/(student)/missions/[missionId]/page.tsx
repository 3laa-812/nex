import { MissionDetail } from "@/features/mission/pages";

export const instant = false;

export default async function Page({ params }: { params: Promise<{ missionId: string }> }) {
  const { missionId } = await params;
  return <MissionDetail missionId={missionId} />;
}
