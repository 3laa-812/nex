import { api } from "./client";
import { send } from "./result";
import type { components } from "./schema";

export type Room = components["schemas"]["Room"];
export type RoomKind = Room["kind"];
export type RoomMessage = components["schemas"]["RoomMessage"];
export type RoomSession = components["schemas"]["RoomSession"];
export type RoomMember = components["schemas"]["RoomMember"];
export type RoomList = components["schemas"]["RoomListResponse"];
export type CreateRoom = components["schemas"]["CreateRoomRequest"];

const room = (id: string) => ({ params: { path: { id } } });
const member = (id: string, userId: string) => ({ params: { path: { id, userId } } });

export const createRoom = (body: CreateRoom) => send(() => api.POST("/v1/rooms", { body }));

/** Joining again is harmless and returns a fresh one-time socket ticket. */
export const joinRoom = (id: string, inviteCode?: string) =>
  send(() => api.POST("/v1/rooms/{id}/join", { ...room(id), body: inviteCode ? { inviteCode } : {} }));

export const leaveRoom = (id: string) => send(() => api.POST("/v1/rooms/{id}/leave", room(id)));
export const closeRoom = (id: string) => send(() => api.POST("/v1/rooms/{id}/close", room(id)));

export const listMessages = (id: string, afterSeq: number) =>
  send(() =>
    api.GET("/v1/rooms/{id}/messages", { params: { path: { id }, query: { afterSeq, limit: 100 } } }),
  );

export const listMembers = (id: string) => send(() => api.GET("/v1/rooms/{id}/members", room(id)));
export const currentSession = (id: string) => send(() => api.GET("/v1/rooms/{id}/session", room(id)));

export const muteMember = (id: string, userId: string, muted: boolean) =>
  send(() => api.POST("/v1/rooms/{id}/members/{userId}/mute", { ...member(id, userId), body: { muted } }));
export const removeMember = (id: string, userId: string) =>
  send(() => api.DELETE("/v1/rooms/{id}/members/{userId}", member(id, userId)));

export const scheduleSession = (id: string, startsAt: string, durationMin: number) =>
  send(() => api.POST("/v1/rooms/{id}/sessions", { ...room(id), body: { startsAt, durationMin } }));
export const startSession = (sessionId: string) =>
  send(() => api.POST("/v1/room-sessions/{id}/start", room(sessionId)));
export const endSession = (sessionId: string) =>
  send(() => api.POST("/v1/room-sessions/{id}/end", room(sessionId)));
export const putGoal = (sessionId: string, goal: string) =>
  send(() => api.PUT("/v1/room-sessions/{id}/goal", { ...room(sessionId), body: { goal } }));
export const checkIn = (sessionId: string, achieved: boolean) =>
  send(() => api.POST("/v1/room-sessions/{id}/checkin", { ...room(sessionId), body: { achieved } }));
