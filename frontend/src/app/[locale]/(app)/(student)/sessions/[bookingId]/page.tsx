import { SessionDetail } from "@/features/mentoring/pages";

export const instant = false;

export default async function Page({ params }: { params: Promise<{ bookingId: string }> }) {
  const { bookingId } = await params;
  return <SessionDetail bookingId={bookingId} backHref="/sessions" />;
}
