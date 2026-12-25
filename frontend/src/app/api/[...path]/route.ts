import { NextResponse, type NextRequest } from "next/server";
import { env } from "@/shared/config/env";

// BFF pass-through: /api/v1/... -> NEX_API_URL/v1/...
// Token pair stays in HttpOnly cookies. The browser only sees the user object.
const FORWARD = ["content-type", "idempotency-key", "if-match", "accept-language"];
const AT = "nex_at";
const RT = "nex_rt";
const secure = process.env.NODE_ENV === "production";

type TokenPair = { accessToken: string; refreshToken: string; user: unknown };

const cookieOptions = {
  httpOnly: true,
  sameSite: "lax" as const,
  secure,
  path: "/",
  maxAge: 60 * 60 * 24 * 30,
};

const inflight = new Map<string, Promise<TokenPair | null>>();

function backendURL(pathWithQuery: string) {
  return new URL(pathWithQuery, env.NEX_API_URL);
}

async function refreshSession(refreshToken: string): Promise<TokenPair | null> {
  const existing = inflight.get(refreshToken);
  if (existing) return existing;
  const work = (async () => {
    try {
      const res = await fetch(backendURL("/v1/auth/refresh"), {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ refreshToken }),
        cache: "no-store",
      });
      if (!res.ok) return null;
      return (await res.json()) as TokenPair;
    } catch {
      return null;
    }
  })().finally(() => inflight.delete(refreshToken));
  inflight.set(refreshToken, work);
  return work;
}

function setAuthCookies(res: NextResponse, pair: TokenPair) {
  res.cookies.set(AT, pair.accessToken, { ...cookieOptions, maxAge: 15 * 60 });
  res.cookies.set(RT, pair.refreshToken, cookieOptions);
}

function clearAuthCookies(res: NextResponse) {
  res.cookies.set(AT, "", { ...cookieOptions, maxAge: 0 });
  res.cookies.set(RT, "", { ...cookieOptions, maxAge: 0 });
}

function forwardHeaders(req: NextRequest, token?: string) {
  const headers = new Headers();
  for (const h of FORWARD) {
    const v = req.headers.get(h);
    if (v) headers.set(h, v);
  }
  if (token) headers.set("authorization", `Bearer ${token}`);
  return headers;
}

async function readPair(res: Response): Promise<TokenPair | null> {
  if (!res.ok) return null;
  const raw = (await res.json()) as Partial<TokenPair>;
  if (!raw.accessToken || !raw.refreshToken) return null;
  return {
    accessToken: raw.accessToken,
    refreshToken: raw.refreshToken,
    user: raw.user,
  };
}

async function handler(req: NextRequest, ctx: RouteContext<"/api/[...path]">) {
  const { path } = await ctx.params;
  const upstreamPath = `/${path.join("/")}${req.nextUrl.search}`;
  const method = req.method;
  const hasBody = !["GET", "HEAD"].includes(method);
  const bodyBuf = hasBody ? await req.arrayBuffer() : undefined;

  // Logout: try to revoke on the backend, then always clear local cookies.
  if (path.join("/") === "v1/auth/logout" && method === "POST") {
    const refresh = req.cookies.get(RT)?.value;
    const headers = forwardHeaders(req, req.cookies.get(AT)?.value);
    const payload = refresh ? JSON.stringify({ refreshToken: refresh }) : undefined;
    if (payload) headers.set("content-type", "application/json");
    await fetch(backendURL(upstreamPath), {
      method: "POST",
      headers,
      body: payload,
      cache: "no-store",
    }).catch(() => undefined);
    const res = new NextResponse(null, { status: 204 });
    clearAuthCookies(res);
    return res;
  }

  // Endpoints that return a TokenPair: store it in cookies, return only user.
  const tokenPath =
    path.join("/") === "v1/auth/email/login" ||
    path.join("/") === "v1/auth/email/verify" ||
    path.join("/") === "v1/auth/account/restore" ||
    path.join("/") === "v1/auth/exchange" ||
    path.join("/") === "v1/auth/refresh";
  if (tokenPath && method === "POST") {
    const headers = forwardHeaders(req, req.cookies.get(AT)?.value);
    const res = await fetch(backendURL(upstreamPath), {
      method: "POST",
      headers,
      body: bodyBuf,
      cache: "no-store",
    });
    if (!res.ok) {
      return new NextResponse(res.body, {
        status: res.status,
        headers: { "content-type": res.headers.get("content-type") ?? "application/problem+json" },
      });
    }
    const pair = await readPair(res);
    if (!pair) {
      return NextResponse.json({ code: "invalid_response" }, { status: 502 });
    }
    const out = NextResponse.json({ user: pair.user }, { status: 200 });
    setAuthCookies(out, pair);
    return out;
  }

  let token = req.cookies.get(AT)?.value;
  let refreshed: TokenPair | null = null;

  const call = async () =>
    fetch(backendURL(upstreamPath), {
      method,
      headers: forwardHeaders(req, token),
      body: bodyBuf,
      cache: "no-store",
    });

  let res = await call();
  if (res.status === 401 && req.cookies.get(RT)?.value) {
    refreshed = await refreshSession(req.cookies.get(RT)!.value);
    if (refreshed) {
      token = refreshed.accessToken;
      res = await call();
    }
  }

  const headers = new Headers();
  const contentType = res.headers.get("content-type");
  if (contentType) headers.set("content-type", contentType);
  const retryAfter = res.headers.get("retry-after");
  if (retryAfter) headers.set("retry-after", retryAfter);
  const etag = res.headers.get("etag");
  if (etag) headers.set("etag", etag);
  const out = new NextResponse(res.body, { status: res.status, headers });
  if (refreshed) setAuthCookies(out, refreshed);
  if (res.status === 401 && req.cookies.get(AT)?.value) clearAuthCookies(out);
  return out;
}

export { handler as GET, handler as POST, handler as PUT, handler as PATCH, handler as DELETE };
