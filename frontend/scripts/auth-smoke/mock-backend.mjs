// Throwaway backend for the slice-1 smoke test: it speaks just enough of
// backend/api/openapi.yaml for the BFF and the route guards to be exercised
// without Postgres, a Go server or a real Google client.
//
//   node scripts/auth-smoke/mock-backend.mjs 8080
//
// It is not a fake for the product: every response shape is copied from the
// contract, and the tokens are obvious placeholders.

import { createServer } from "node:http";

const port = Number(process.argv[2] ?? 8080);
const iso = (ms) => new Date(Date.now() + ms).toISOString();

const me = (roles) => ({
  id: "00000000-0000-7000-8000-000000000001",
  email: "student@example.com",
  displayName: "Malak",
  handle: null,
  locale: "ar",
  timezone: "Africa/Cairo",
  avatarMediaId: null,
  roles,
  flags: {},
  entitlements: [],
  handleChangedAt: null,
  handleChangeableAt: null,
  createdAt: iso(-86400000),
});

const pair = (accessToken, refreshToken) => ({
  accessToken,
  accessExpiresAt: iso(15 * 60_000),
  refreshToken,
  refreshExpiresAt: iso(30 * 24 * 60 * 60_000),
  user: me(["student"]),
});

const json = (res, status, body) => {
  res.writeHead(status, { "content-type": "application/json" });
  res.end(body === undefined ? "" : JSON.stringify(body));
};

const server = createServer(async (req, res) => {
  const url = new URL(req.url ?? "/", `http://127.0.0.1:${port}`);
  let raw = "";
  for await (const chunk of req) raw += chunk;
  const body = raw ? JSON.parse(raw) : {};
  const bearer = (req.headers.authorization ?? "").replace(/^Bearer /, "");

  if (req.method === "POST" && url.pathname === "/v1/auth/exchange") {
    if (body.idToken !== "good-token") return json(res, 401, { code: "invalid_provider_proof" });
    return json(res, 200, pair("at-1", "rt-1"));
  }

  if (req.method === "POST" && url.pathname === "/v1/auth/refresh") {
    if (body.refreshToken === "rt-1") return json(res, 200, pair("at-2", "rt-2"));
    if (body.refreshToken === "rt-2") return json(res, 200, pair("at-3", "rt-3"));
    return json(res, 401, { code: "invalid_refresh_token" });
  }

  if (req.method === "POST" && url.pathname === "/v1/auth/logout") {
    res.writeHead(204);
    return res.end();
  }

  if (req.method === "GET" && url.pathname === "/v1/me") {
    if (["at-1", "at-2", "at-3"].includes(bearer)) return json(res, 200, me(["student"]));
    return json(res, 401, { code: "unauthenticated" });
  }

  if (req.method === "GET" && url.pathname === "/v1/me/bootstrap") {
    if (!["at-1", "at-2", "at-3"].includes(bearer)) return json(res, 401, { code: "unauthenticated" });
    return json(res, 200, { user: me(["student"]), unreadCount: 0, syncCursor: 0, onboardingDone: true });
  }

  // Anything else: a private endpoint the BFF must not reach without a token.
  if (!["at-1", "at-2", "at-3"].includes(bearer)) return json(res, 401, { code: "unauthenticated" });
  return json(res, 200, { ok: true, path: url.pathname });
});

server.listen(port, "127.0.0.1", () => console.log(`mock backend on ${port}`));
