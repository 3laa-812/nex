import createClient from "openapi-fetch";
import type { paths } from "./schema";

// Browser code calls the same-origin BFF (/api/*), never the Go API directly.
// The BFF attaches the access token from the HttpOnly cookie.
export const api = createClient<paths>({ baseUrl: "/api" });

/** RFC 9457 problem from the backend. Switch on `code`, never on text. */
export type Problem = {
  type: string;
  title: string;
  status: number;
  code: string;
  detail?: string;
  request_id?: string;
};

/** New Idempotency-Key per user intent (reuse it on retries of that intent). */
export const idempotencyKey = () => crypto.randomUUID();
