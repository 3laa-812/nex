import "server-only";

import { NextResponse, type NextRequest } from "next/server";
import { env } from "@/shared/config/env";
import { applySessionCookies, clearSessionCookies } from "./http";
import { refreshSession } from "./refresh";
import { ACCESS_COOKIE, REFRESH_COOKIE } from "./tokens";

/**
 * BFF pass-through: /api/v1/... -> NEX_API_URL/v1/...
 *
 * Adds the bearer token from the HttpOnly cookie, and on a 401 rotates the
 * session once (single-flight, see refresh.ts) and retries the same request.
 * The browser never sees a token and never needs to know a refresh happened.
 */
const FORWARD = ["content-type", "idempotency-key", "if-match", "accept-language", "accept"];
const PASSTHROUGH = ["content-type", "cache-control", "retry-after", "etag"];

function upstreamUrl(req: NextRequest, path: string[]): URL {
  return new URL(`/${path.join("/")}${req.nextUrl.search}`, env.NEX_API_URL);
}

function headersFor(req: NextRequest, accessToken?: string): Headers {
  const headers = new Headers();
  for (const name of FORWARD) {
    const value = req.headers.get(name);
    if (value) headers.set(name, value);
  }
  if (accessToken) headers.set("authorization", `Bearer ${accessToken}`);
  return headers;
}

async function send(req: NextRequest, url: URL, accessToken: string | undefined, body: ArrayBuffer | undefined) {
  return fetch(url, {
    method: req.method,
    headers: headersFor(req, accessToken),
    body,
    cache: "no-store",
    redirect: "manual",
  });
}

function toResponse(upstream: Response): NextResponse {
  const headers = new Headers();
  for (const name of PASSTHROUGH) {
    const value = upstream.headers.get(name);
    if (value) headers.set(name, value);
  }
  headers.set("cache-control", "no-store");
  return new NextResponse(upstream.body, { status: upstream.status, headers });
}

/** Auth endpoints must never trigger a refresh-retry: a failed sign-in is a
 *  failed sign-in, not an expired session. */
const isAuthPath = (path: string[]) => path[0] === "v1" && path[1] === "auth";

export async function forward(req: NextRequest, path: string[]): Promise<NextResponse> {
  const url = upstreamUrl(req, path);
  const body = ["GET", "HEAD"].includes(req.method) ? undefined : await req.arrayBuffer();
  const accessToken = req.cookies.get(ACCESS_COOKIE)?.value;

  const first = await send(req, url, accessToken, body);
  if (first.status !== 401 || isAuthPath(path)) return toResponse(first);

  const refreshToken = req.cookies.get(REFRESH_COOKIE)?.value;
  if (!refreshToken) return toResponse(first);

  const tokens = await refreshSession(refreshToken);
  if (!tokens) return clearSessionCookies(toResponse(first));

  const retried = await send(req, url, tokens.accessToken, body);
  return applySessionCookies(toResponse(retried), tokens);
}
