import { MentorBooking } from "@/features/mentoring/pages";

export const instant = false;

export default async function Page({ params }: { params: Promise<{ mentorId: string }> }) {
  const { mentorId } = await params;
  return <MentorBooking mentorId={mentorId} />;
}
