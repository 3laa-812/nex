# NEX tokens (Spark v1.0.0)

Copied verbatim from the NEX Design System artifact
(https://claude.ai/code/artifact/11233ffd-f515-4685-947e-acfebf6a3044):

- `tokens.css`: source of truth. **Do not edit by hand here.** Change the design
  system first, then copy the new file over this one.
- `tokens.json`: the same tokens in W3C DTCG format (for Figma, charts, native).

App-specific glue lives outside this folder:
- `../fonts.ts` + `../fonts.css`: self-hosted fonts and the font stacks that point at them.
- `../components.css`: component classes built only from `--nex-*` tokens.
- `src/app/globals.css`: the Tailwind v4 theme that maps tokens to utilities.

Rules (full text in `frontend/DESIGN.md`): components use semantic tokens
(`--nex-color-*`), never primitives (`--nex-ink-600`) and never raw hex.

`extensions.css` holds the values the app needs that the design system does not
have yet (title, subtitle and timer sizes, muted text on ink, Arabic size
steps). Add them to the design system, then delete them here.
