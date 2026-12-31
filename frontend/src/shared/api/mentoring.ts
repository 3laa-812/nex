import { api } from "./client";
import { send } from "./result";
import type { components } from "./schema";

type Schema = components["schemas"];

export type Booking = Schema["Booking"];
export type NewBooking = Schema["CreateBookingRequest"];
export type ActionState = Schema["ActionItem"]["state"];
export type AvailabilityRule = Schema["AvailabilityRule"];
export type NewFeedback = Schema["CreateFeedbackRequest"];

// The server requires a key on these two, but openapi.yaml does not declare the
// header, hence the cast.
const keyed = (key: string) => ({ "Idempotency-Key": key }) as never;
const booking = (id: string) => ({ path: { id } });

export const createBooking = (body: NewBooking, key: string) =>
  send(() => api.POST("/v1/bookings", { params: { header: keyed(key) }, body }));

export const cancelBooking = (id: string, key: string) =>
  send(() =>
    api.POST("/v1/bookings/{id}/cancel", {
      params: { ...booking(id), header: keyed(key) },
    }),
  );

export const completeBooking = (id: string) =>
  send(() => api.POST("/v1/bookings/{id}/complete", { params: booking(id) }));

export const reportNoShow = (id: string) =>
  send(() => api.POST("/v1/bookings/{id}/no-show", { params: booking(id) }));

export const putMeetingLink = (id: string, meetingUrl: string) =>
  send(() =>
    api.PUT("/v1/bookings/{id}/meeting-link", { params: booking(id), body: { meetingUrl } }),
  );

/** `version` is the one read; 0 means no notes exist yet. */
export const putNotes = (id: string, body: Schema["PutNotesRequest"], version: number) =>
  send(() =>
    api.PUT("/v1/bookings/{id}/notes", {
      params: { ...booking(id), header: { "If-Match": String(version) } },
      body,
    }),
  );

export const createActionItem = (id: string, body: Schema["CreateActionItemRequest"]) =>
  send(() => api.POST("/v1/bookings/{id}/action-items", { params: booking(id), body }));

export const setActionState = (itemId: string, state: ActionState) =>
  send(() =>
    api.PATCH("/v1/action-items/{id}", { params: booking(itemId), body: { state } }),
  );

export const createFeedback = (id: string, body: NewFeedback) =>
  send(() => api.POST("/v1/bookings/{id}/feedback", { params: booking(id), body }));

/** Replaces every weekly rule and all time off. */
export const putAvailability = (rules: AvailabilityRule[]) =>
  send(() => api.PUT("/v1/me/availability", { body: { rules, timeOff: [] } }));
