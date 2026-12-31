import "server-only";
import { readSession } from "@/shared/api/read.server";
import type { components } from "@/shared/api/schema";

type Schema = components["schemas"];

export const listMentors = () => readSession<Schema["MentorListResponse"]>("/v1/mentors?limit=100");

export const getAvailability = (mentorId: string, from: Date, to: Date) =>
  readSession<Schema["AvailabilityResponse"]>(
    `/v1/mentors/${mentorId}/availability?${new URLSearchParams({
      from: from.toISOString(),
      to: to.toISOString(),
    })}`,
  );

export const listMyBookings = (cursor?: string) =>
  readSession<Schema["BookingListResponse"]>(
    `/v1/me/bookings${cursor ? `?${new URLSearchParams({ cursor })}` : ""}`,
  );

export const getBooking = (id: string) => readSession<Schema["Booking"]>(`/v1/bookings/${id}`);
export const getBrief = (id: string) =>
  readSession<Schema["BookingBrief"]>(`/v1/bookings/${id}/brief`);
export const getNotes = (id: string) =>
  readSession<Schema["SessionNotes"]>(`/v1/bookings/${id}/notes`);
// These two answer with a bare array, not an { items } envelope.
export const getActionItems = (id: string) =>
  readSession<Schema["ActionItem"][]>(`/v1/bookings/${id}/action-items`);
export const getFeedback = (id: string) =>
  readSession<Schema["Feedback"][]>(`/v1/bookings/${id}/feedback`);
