// Admin (B2): content, verification ops, flags.
// TODO: the route-group layout must check the session + role server-side
// (GET /v1/me via the BFF) and redirect to /sign-in when missing.
export default function Page() {
  return <main className="flex-1 px-4 py-8">/admin</main>;
}
