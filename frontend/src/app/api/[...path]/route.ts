import type { NextRequest } from "next/server";
import { forward } from "@/shared/auth/bff";

export async function handler(req: NextRequest, ctx: RouteContext<"/api/[...path]">) {
  const { path } = await ctx.params;
  return forward(req, path);
}

export { handler as GET, handler as POST, handler as PUT, handler as PATCH, handler as DELETE };
