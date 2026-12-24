// Auth error codes, shared by the BFF and the sign-in UI. Kept out of
// http.ts because that file is server-only and the browser needs these names.

export const AUTH_ERROR_CODES = [
  "invalid_request",
  "provider_rejected",
  "account_suspended",
  "rate_limited",
  "unavailable",
  "not_signed_in",
  "origin_mismatch",
  "network",
] as const;

export type AuthErrorCode = (typeof AUTH_ERROR_CODES)[number];

export function isAuthErrorCode(value: unknown): value is AuthErrorCode {
  return typeof value === "string" && (AUTH_ERROR_CODES as readonly string[]).includes(value);
}
