import { cookies } from "next/headers";
import type { NextRequest } from "next/server";
import { env } from "@/shared/config/env";

// BFF pass-through: /api/v1/... -> NEX_API_URL/v1/...
// TODO(auth): single-flight refresh on 401 (one refresh per session, others
// wait), cookie rotation, and an allowlist of forwarded headers.
const FORWARD = ["content-type", "idempotency-key", "if-match", "accept-language"];

async function handler(
  req: NextRequest,
  ctx: RouteContext<"/api/[...path]">,
) {
  const { path } = await ctx.params;
  const url = new URL(`/${path.join("/")}${req.nextUrl.search}`, env.NEX_API_URL);
  const headers = new Headers();
  for (const h of FORWARD) {
    const v = req.headers.get(h);
    if (v) headers.set(h, v);
  }
  const token = (await cookies()).get("nex_at")?.value;
  if (token) headers.set("authorization", `Bearer ${token}`);

  const res = await fetch(url, {
    method: req.method,
    headers,
    body: ["GET", "HEAD"].includes(req.method) ? undefined : await req.arrayBuffer(),
    cache: "no-store",
  });
  return new Response(res.body, { status: res.status, headers: res.headers });
}

export { handler as GET, handler as POST, handler as PUT, handler as PATCH, handler as DELETE };
