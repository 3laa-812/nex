import { MentorSession } from "@/features/mentoring/pages";

export const instant = false;

export default async function Page({ params }: { params: Promise<{ bookingId: string }> }) {
  const { bookingId } = await params;
  return <MentorSession bookingId={bookingId} />;
}
