<!-- BEGIN:nextjs-agent-rules -->

## This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->

<!-- BEGIN:nextjs-agent-upgrade -->

## Next.js upgrade reminders

Upgrade reminders emitted by this project's installed Next.js CLI during `next dev` or `next build` are part of the `experimental.agentUpgrade` workflow. Follow these reminders' instructions while respecting user instructions declining upgrades.

<!-- END:nextjs-agent-upgrade -->

## NEX frontend rules

- Feature-sliced: `src/app/[locale]/(public|auth|student|mentor|admin)` →
  `src/features` → `src/entities` → `src/shared/{ui,api,realtime,offline,auth,i18n,flags,analytics,motion,config,lib}`.
- Middleware is `src/proxy.ts` (Next 16). `params` is async: always `await params`.
- Browser code calls only the BFF (`/api/*` via `shared/api/client.ts`).
  Tokens live in HttpOnly cookies, never in JS.
- API types come from `pnpm api:gen` (`src/shared/api/schema.d.ts`). Do not edit them by hand.
- **Read `frontend/DESIGN.md` before any UI work.** It is the NEX design system
  (Spark v1.0.0): tokens, Arabic/RTL rules, components, motion, a11y gates.
- Tokens: `src/shared/ui/tokens/tokens.css` is copied from the design system;
  never edit it here. Tailwind maps them in `src/app/globals.css` (default palette
  removed): `bg-surface`, `text-muted`, `border-line`, `shadow-md`, `rounded-pill`…
  Never raw hex, never `dark:` for colors (tokens switch themselves).
- Build screens only from `@/shared/ui` (Button, Card, StatusChip, Heading, Input,
  Textarea, Select, ChoiceGroup, Rise, Icon, Logo). Check `/[locale]/design-system`
  before writing markup.
- Missing a component or variant? Add it to `shared/ui` with its gallery entry and
  test, then use it. Missing a value? Add it to the design system, re-copy
  `tokens.css`, then map it in `globals.css`.
- Never disable a design lint rule to make a screen pass.
  Their styles are `.nex-*` classes in `src/shared/ui/components.css`, built only
  from tokens; mirror through `--nex-dir`. Check new UI on `/[locale]/design-system`
  in LTR/RTL × light/dark.
- Lint blocks, in screens: raw `button/input/select/textarea/table`, inline `style`,
  and arbitrary classes. Everywhere: physical classes (`ml-`, `text-left`…), raw
  colors, upward layer imports, `next/link`, and ar/en message drift. CSS is checked
  by `scripts/check-design.mjs`.
- Locale-aware navigation comes from `@/shared/i18n/navigation`, not `next/link`.
- Checks: `pnpm lint && pnpm typecheck && pnpm test && pnpm build`.
