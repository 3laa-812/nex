# Rules for coding agents (whole repo)

Read before changing anything:
- `docs/AGENT_BACKEND_PROMPT.md`: backend conventions and build order.
- `docs/VERSIONS.md`: pinned versions; never bump casually or add unpinned deps.
- `frontend/AGENTS.md` and `frontend/DESIGN.md`: Next.js 16 changes and the NEX design system rules.

Repo-wide rules:
1. The API contract is `backend/api/openapi.yaml`. Change it first, regenerate
   both sides, then implement.
2. Small PRs, one module or feature each, with tests. CI must be green.
3. No secrets in code or logs. Config comes from env (`NEX_*`).
4. Arabic is the default locale, and every UI is RTL-correct: use logical CSS
   (start/end, ms/me, ps/pe). User-facing strings live in `frontend/messages/*.json`.
5. Frontend imports flow `app → features → entities → shared`, never upward.
6. Backend modules never import another module's adapters or query another
   module's schema.
7. When a decision is open (see the prompt §7), ask rather than guess.
