import { ReviewAssignment } from "@/features/review/pages";

export const instant = false;

export default async function Page({ params }: { params: Promise<{ assignmentId: string }> }) {
  const { assignmentId } = await params;
  return <ReviewAssignment assignmentId={assignmentId} />;
}
