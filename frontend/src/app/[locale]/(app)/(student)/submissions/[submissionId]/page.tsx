import { SubmissionPage } from "@/features/mission/submission";

export const instant = false;

export default async function Page({ params }: { params: Promise<{ submissionId: string }> }) {
  const { submissionId } = await params;
  return <SubmissionPage submissionId={submissionId} />;
}
