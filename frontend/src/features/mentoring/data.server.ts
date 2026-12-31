import "server-only";
import { readSession } from "@/shared/api/read.server";
import type { components } from "@/shared/api/schema";

type Schema = components["schemas"];

export const listMentors = () => readSession<Schema["MentorListResponse"]>("/v1/mentors");
export const getBooking = (id: string) => readSession<Schema["Booking"]>(`/v1/bookings/${id}`);
export const getBrief = (id: string) => readSession<Schema["BookingBrief"]>(`/v1/bookings/${id}/brief`);
export const getNotes = (id: string) => readSession<Schema["SessionNotes"]>(`/v1/bookings/${id}/notes`);
export const getActionItems = (id: string) =>
  readSession<{ items: Schema["ActionItem"][] }>(`/v1/bookings/${id}/action-items`);
