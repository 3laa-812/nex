import "server-only";
import { getSessionResponse } from "@/shared/auth/server";
import type { components } from "@/shared/api/schema";

type Schema = components["schemas"];
export type Read<T> = { kind: "ok"; value: T } | { kind: "missing" | "error" | "forbidden" };

async function read<T>(response: Promise<Response | null>): Promise<Read<T>> {
  try {
    const res = await response;
    if (res?.status === 403) return { kind: "forbidden" };
    if (res?.status === 404) return { kind: "missing" };
    if (!res?.ok) return { kind: "error" };
    return { kind: "ok", value: (await res.json()) as T };
  } catch {
    return { kind: "error" };
  }
}

const session = <T,>(path: string) => read<T>(getSessionResponse(path));

export const listMentors = () => session<Schema["MentorListResponse"]>("/v1/mentors");
export const getBooking = (id: string) => session<Schema["Booking"]>(`/v1/bookings/${id}`);
export const getBrief = (id: string) => session<Schema["BookingBrief"]>(`/v1/bookings/${id}/brief`);
export const getNotes = (id: string) => session<Schema["SessionNotes"]>(`/v1/bookings/${id}/notes`);
export const getActionItems = (id: string) =>
  read<{ items: Schema["ActionItem"][] }>(getSessionResponse(`/v1/bookings/${id}/action-items`));
