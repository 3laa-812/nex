import { api } from "./client";
import { send } from "./result";
import type { components } from "./schema";

export type AccountChanges = components["schemas"]["UpdateMeRequest"];

export const updateMe = (body: AccountChanges) => send(() => api.PATCH("/v1/me", { body }));
