// Throwaway backend for the auth smoke test: it speaks just enough of
// backend/api/openapi.yaml for the catch-all BFF and the route guards to be
// exercised without Postgres, a Go server or a real Google client.
//
//   node scripts/auth-smoke/mock-backend.mjs 8080
//
// Every response shape is copied from the contract. at-1 is deliberately
// "expired": the first /v1/me with it answers 401, which is what makes the BFF
// refresh-and-retry path observable.

import { createServer } from "node:http";

const port = Number(process.argv[2] ?? 8080);
const iso = (ms) => new Date(Date.now() + ms).toISOString();
const LIVE = ["at-2", "at-3"];
const TRACK_IDS = ["00000000-0000-7000-8000-0000000000c1", "00000000-0000-7000-8000-0000000000c2"];
const ROLE_IDS = ["00000000-0000-7000-8000-0000000000d1", "00000000-0000-7000-8000-0000000000d2"];

// The profile is stateful on purpose: a PUT has to be visible to the next GET,
// otherwise "the answer was saved" cannot be checked.
let profileState = {
  userId: "00000000-0000-7000-8000-000000000001",
  university: null,
  faculty: "Computer science",
  studyYear: 3,
  graduationYear: null,
  goal: "internship",
  targetRoleId: null,
  weeklyHours: null,
  bio: null,
  links: [],
  trackInterest: [],
  onboardingDone: false,
  version: 1,
};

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
    if (LIVE.includes(bearer)) return json(res, 200, me(["student"]));
    return json(res, 401, { code: "unauthenticated" });
  }

  if (req.method === "GET" && url.pathname === "/v1/me/bootstrap") {
    if (!LIVE.includes(bearer)) return json(res, 401, { code: "unauthenticated" });
    return json(res, 200, { user: me(["student"]), unreadCount: 0, syncCursor: 0, onboardingDone: false });
  }

  if (req.method === "GET" && url.pathname === "/v1/me/student-profile") {
    if (!LIVE.includes(bearer)) return json(res, 401, { code: "unauthenticated" });
    res.writeHead(200, { "content-type": "application/json", etag: `W/"${profileState.version}"` });
    return res.end(JSON.stringify(profileState));
  }

  if (req.method === "PUT" && url.pathname === "/v1/me/student-profile") {
    if (!LIVE.includes(bearer)) return json(res, 401, { code: "unauthenticated" });
    const current = Number((req.headers["if-match"] ?? `"${profileState.version}"`).replace(/[^0-9]/g, "")) || 0;
    if (current !== profileState.version) return json(res, 412, { code: "version_conflict" });
    profileState = { ...profileState, ...body, version: current + 1 };
    res.writeHead(200, { "content-type": "application/json", etag: `W/"${profileState.version}"` });
    return res.end(JSON.stringify(profileState));
  }

  if (req.method === "GET" && url.pathname === "/v1/me/dashboard") {
    if (!LIVE.includes(bearer)) return json(res, 401, { code: "unauthenticated" });
    return json(res, 200, {
      activity: { currentStreak: 0, longestStreak: 0, weekDays: [] },
      upcomingMentoring: [],
      openActionItems: [],
      recommendations: { items: [], nextCursor: null },
    });
  }

  if (req.method === "GET" && url.pathname === "/v1/tracks") {
    return json(res, 200, {
      items: [
        { id: TRACK_IDS[0], slug: "frontend", name: { ar: "الواجهات", en: "Frontend" }, family: "engineering", position: 1 },
        { id: TRACK_IDS[1], slug: "data", name: { ar: "البيانات", en: "Data" }, family: "engineering", position: 2 },
      ],
    });
  }

  if (req.method === "GET" && url.pathname === "/v1/job-roles") {
    const trackId = url.searchParams.get("trackId") ?? TRACK_IDS[0];
    return json(res, 200, {
      items: [
        { id: ROLE_IDS[0], trackId, slug: "frontend-developer", name: { ar: "مطوّر واجهات", en: "Frontend developer" }, level: "junior", skills: [] },
        { id: ROLE_IDS[1], trackId, slug: "qa-engineer", name: { ar: "مهندس اختبار", en: "QA engineer" }, level: "mid", skills: [] },
      ],
      nextCursor: null,
    });
  }

  if (!LIVE.includes(bearer)) return json(res, 401, { code: "unauthenticated" });
  return json(res, 200, { ok: true, path: url.pathname });
});

server.listen(port, "127.0.0.1", () => console.log(`mock backend on ${port}`));
