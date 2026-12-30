import { PublicProfilePage } from "@/features/evidence/pages";

export const instant = false;

export default async function Page({ params }: { params: Promise<{ handle: string }> }) {
  const { handle } = await params;
  return <PublicProfilePage handle={handle} />;
}
