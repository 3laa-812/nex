# NEX — DESIGN.md

> Instructions for any AI agent or developer who builds UI for NEX ("your next step").
> Read this file fully before writing or changing any interface, copy, icon, or animation.
> Files that go with it: `tokens.css` (source of truth), `tokens.json` (same tokens, W3C DTCG format).
> Version 1.0.0 · Direction: **Spark** · Languages: **English (LTR) and Arabic (RTL), equal priority**.

---

## 0. Ground rules for agents

These rules override your own taste. If a task conflicts with a rule, follow the rule and say so.

1. **Tokens only.** Never write a raw hex color, pixel spacing value, font name, duration, or easing curve in component code. Use a `--nex-*` variable (or the Tailwind mapping in section 12). If a needed value does not exist, add a token first and say you did.
2. **Bilingual by default.** Every screen, component, empty state, error, email, and notification must work in both English and Arabic from the first commit. Arabic is not a later translation pass and not a mirrored copy of English.
3. **Logical properties only.** Never use `left`, `right`, `margin-left`, `padding-right`, `text-align: left`, `float`, `border-left`, `border-top-left-radius`, `translateX(positive)` for layout. Use `inline-start/end`, `block-start/end`, `text-align: start`, and the `--nex-dir` multiplier (section 9).
4. **Never hard-code text.** All strings come from the i18n catalog with an ICU message. No string concatenation to build sentences. No pluralization with `n === 1`.
5. **Both themes.** Every surface works in light and dark. Never use a color that is defined for one theme only.
6. **Accessible first.** WCAG 2.2 AA minimum, keyboard operable, visible focus, reduced motion respected. Section 10.
7. **Evidence, not decoration.** NEX is a Career Proof Network. Trust signals (verified, confidence, reviewer) must be truthful and data-driven. Never fake them for looks.
8. **One bold move per screen.** Spark is energetic, but every screen picks one hero moment (a big headline, a sticker, a 3D object). Everything around it stays calm.
9. **When unsure, ask or choose the simpler option.** Do not invent new colors, new shapes, new fonts, or new motion patterns.

---

## 1. Brand

| | |
|---|---|
| Name | **NEX** (always uppercase Latin, in both languages; never transliterated, never translated) |
| Tagline | EN: *Your next step* · AR: *خطوتك التالية* |
| Product core | Career Proof Network: **Potential → Practice → Proof → Opportunity** |
| Personality | Energetic and youthful, but polished. A notebook someone made with care: hand-drawn marks, hard-edged stickers, bright inks on warm paper. |
| Metaphor | The staircase. Progress is climbing real steps, and each step leaves evidence. |
| Audience | University students and early-career engineers in Egypt and the Arab region; mentors; hiring companies; universities. |

### Voice

- Direct, warm, short. Talk to the student as "you" (EN) / second person (AR).
- Celebrate evidence, not effort: "Mentor verified your process" beats "Great job!".
- Never shame. Missed deadlines get a next step, not a penalty message.
- No hype words ("revolutionary", "unlock your potential"), no emoji as UI icons, no exclamation marks in errors.

### Logo and mark

- Wordmark: `NEX` in Bricolage Grotesque 800, tracking `-0.03em`, with the **X rotated 9° (mirrored to −9° in RTL)** in `--nex-color-accent-strong`.
- Mark: yellow organic blob holding an ink-blue staircase path ending in a pink dot.
- The wordmark is Latin and stays left-to-right in Arabic layouts. **Never mirror the logo, never translate it.**
- The mark's staircase may be flipped horizontally in large illustrations in RTL so the climb goes toward the reading direction. In the small logo lockup it stays as drawn.
- Clear space: one X-height on all sides. Minimum size: 24px tall.

---

## 2. Tokens

Use `tokens.css`. Summary of the structure:

| Layer | Prefix | Used by |
|---|---|---|
| Primitive color | `--nex-ink-*`, `--nex-pink-*`, `--nex-sun-*`, `--nex-paper-*`, `--nex-green-*`, `--nex-red-*` | Only inside `tokens.css`, charts, and illustrations |
| Semantic color | `--nex-color-*` | **All components** |
| Type | `--nex-font-*`, `--nex-text-*`, `--nex-leading-*`, `--nex-tracking-*` | Typography |
| Space | `--nex-space-*` (4px base) | Layout |
| Shape | `--nex-radius-*`, `--nex-border-*`, `--nex-shadow-*`, `--nex-tilt-*` | Surfaces |
| Motion | `--nex-dur-*`, `--nex-ease-*`, `--nex-perspective-*` | Animation |
| Direction | `--nex-dir` (+1 LTR, −1 RTL) | Shadows, tilts, directional motion |

Rules:
- Components reference semantic tokens. Primitives are never used directly in a component.
- Theme switching changes semantic tokens only. Do not branch on theme inside components.
- New tokens need a name that says the role, not the value (`--nex-color-surface-sun`, not `--nex-color-yellow`).

---

## 3. Color

### Palette

| Role | Token | Light | Dark |
|---|---|---|---|
| Page | `--nex-color-bg` | `#F6F0E4` paper | `#0E1240` night ink |
| Card / surface | `--nex-color-surface` | `#FFFCF4` | `#161C5A` |
| Sunken | `--nex-color-surface-sunken` | `#EBE3D2` | `#0A0D2E` |
| Text | `--nex-color-text` | `#1F2A8A` ink | `#F6F0E4` |
| Muted text | `--nex-color-text-muted` | `#434C94` | `#B4B9E3` |
| Lines and borders | `--nex-color-line` | `#1F2A8A` | `#F6F0E4` |
| Accent (hero) | `--nex-color-accent` | `#FF5C9E` pink | `#FF5C9E` |
| Highlight | `--nex-color-highlight` | `#FFD84D` sun | `#FFD84D` |
| Brand ink | `--nex-color-brand` | `#1F2A8A` | `#F6F0E4` |
| Focus ring | `--nex-color-focus` | `#1F2A8A` | `#FFD84D` |
| Success / Danger | `--nex-color-success`, `--nex-color-danger` | `#12724A`, `#B3162F` | `#5FD19A`, `#FF7A8E` |

Body text is **ink blue on paper**, not black. There is no black and no grey in the system; neutrals are warm paper tones and ink-tinted blues.

### Contrast (measured, WCAG 2.2)

| Pair | Ratio | Allowed use |
|---|---|---|
| Ink `#1F2A8A` on paper `#F6F0E4` | 10.5:1 | All text |
| Ink on card `#FFFCF4` | 11.7:1 | All text |
| Ink on sun `#FFD84D` | 8.6:1 | All text |
| Ink on pink-100 `#FFD0E2` | 8.8:1 | All text |
| Cream on ink | 10.5:1 | All text |
| Muted `#434C94` on paper | 6.9:1 | Secondary text |
| Pink-600 `#B8206A` on paper | 5.4:1 | Pink **text** on light |
| **Ink on pink `#FF5C9E`** | **4.1:1** | **Large (≥24px) or bold ≥18.66px text only.** Never body or small text. |
| **Pink `#FF5C9E` on paper** | **2.5:1** | **Never as text. Decoration, fills, borders, and icons next to text only.** |
| Cream on night `#0E1240` | 15.7:1 | All text, dark |
| Muted-dark on night | 9.3:1 | Secondary text, dark |
| Pink on night | 6.2:1 | Text allowed in dark |

### Usage rules

- **Ratio**: about 60% paper/surface, 25% ink (text, lines, ink fills), 10% pink, 5% sun. One loud color (pink or sun) dominates a given component, not both.
- Pink and sun are **fills and marks**. Pink text on light must use `--nex-color-text-accent`.
- Never use a gradient. Spark is flat ink-on-paper. Depth comes from hard shadows, overlap, `mix-blend-mode: multiply`, and 3D objects.
- Overlapping blobs use `mix-blend-mode: multiply` in light and plain overlap with opacity in dark.
- Status is never color alone: always pair color with an icon, label, or shape.
- Do not introduce any other hue. The staircase-image gradient palette was explicitly rejected.

---

## 4. Typography

### Families

| Role | Latin | Arabic |
|---|---|---|
| UI and body | Bricolage Grotesque 500, 700, 800 | Cairo 500, 700 |
| Display / headlines | Bricolage Grotesque 800 | Lalezar (headlines only) with Cairo fallback |
| Handwritten accents | Caveat 700 | Aref Ruqaa 700 |
| Code and tokens | JetBrains Mono | JetBrains Mono (always LTR) |

Font stacks put Bricolage first and Cairo second, so mixed-script text resolves per glyph: Latin in Bricolage, Arabic in Cairo. This is intentional and works in both directions. Do not reorder.

### Scale

| Token | Size | Use |
|---|---|---|
| `--nex-text-2xs` | 12px | Captions, legal |
| `--nex-text-xs` | 13.5px | Labels, helper text |
| `--nex-text-sm` | 14.5px | Card body |
| `--nex-text-md` | 16px | Body |
| `--nex-text-lg` | 18px | Lead paragraph |
| `--nex-text-xl` | 24px | Card section titles |
| `--nex-text-2xl` | 36px | Card titles |
| `--nex-text-3xl` | 56px | Page titles |
| `--nex-text-4xl` | 96px | Hero only, one per screen |
| `--nex-hand-sm/md/lg` | 22 / 28 / 34px | Handwritten annotations |

Mobile (< 640px): hero 56px, page title 40px, card title 28px. Never shrink body below 16px for inputs (prevents iOS zoom).

### Rules for both languages

- Weights: 500 body, 700 emphasis, 800 display. No 400, no 300.
- Display: line-height `0.96`, tracking `-0.035em`. **Latin only.**
- Body: line-height `1.5`, line length 45 to 75 characters.
- Handwritten text (Caveat / Aref Ruqaa) is for annotations only: sticker labels, "that's the proof!" notes, section tags. Never for buttons, nav, forms, or anything a user must read to complete a task.
- Use `text-wrap: balance` on headlines and `text-wrap: pretty` on paragraphs.
- Numbers in tables and counters use `font-variant-numeric: tabular-nums`.

### Rules for Arabic (non-negotiable)

- `letter-spacing: 0` always. Any tracking breaks letter joining. The `:lang(ar)` block in `tokens.css` enforces it; do not override it.
- **No uppercase, no italics, no faux bold, no `text-transform`.** Use weight and size for emphasis.
- Line-height: body `1.8`, display `1.3`. Arabic ascenders and diacritics need room; Latin line-heights clip them.
- Size: Arabic reads smaller at the same px. Use **+1px on UI text and +2px to +4px on display** relative to the Latin size when text is set in Arabic alone. Keep tokens, adjust through the `:lang(ar)` override.
- No tashkeel (diacritics) in UI copy unless disambiguation requires it.
- Lalezar is for headlines of 28px and above. Below that, use Cairo 700.
- Do not underline Arabic text for emphasis (it cuts descenders). Use weight, color, or a highlighter swipe behind the word instead.
- Do not justify Arabic text. Use `text-align: start`. Do not stretch with kashida.
- Hand-drawn underlines and highlighter swipes sit **behind** the text and must be mirrored so they start from the inline-start edge.

---

## 5. Spacing and layout

- 4px base unit. Use the `--nex-space-*` scale. No off-scale values.
- Page gutter: `max(var(--nex-gutter), env(safe-area-inset-inline-start))` on both inline sides.
- Container: max `1200px`, centered. Content width for reading: 65ch.
- Grid: 12 columns desktop, 8 tablet, 4 mobile; gutter 24px desktop, 16px mobile. Grids use `grid-template-columns` and flow with the writing direction automatically.
- Breakpoints: 640, 768, 1024, 1280. Design mobile first (360px minimum width).
- Touch targets: **44px minimum** height and width, with at least 8px between targets.
- Stack with `gap`, never with margins between siblings.
- Card padding: `24px 22px 22px` (desktop), `20px 16px 18px` (mobile).
- Sections separate with `--nex-space-16` desktop, `--nex-space-10` mobile.

---

## 6. Shape, borders, shadows, tilt, texture

- **Borders**: `2.5px solid var(--nex-color-line)` for cards, 2px for inputs and chips, 3px for emphasized outlines. Borders are always the line color, never a tint.
- **Radius**: cards use the asymmetric hand-cut corners (`--nex-card-r-*`), applied with logical corner properties so they mirror. Buttons and chips are pill. Loop steps and decorative objects use the blob radii.
- **Shadows**: hard offset only, zero blur. `--nex-shadow-md` (pink) on primary buttons, `--nex-shadow-blob` (ink) on selected loop steps. Soft blurred shadows are not part of the system.
- **Tilt**: cards and stickers sit at a slight angle (`--nex-tilt-1..3`). Alternate the sign between neighbors (−1.4°, +1.2°). **Multiply by `--nex-dir`** so tilts mirror in RTL. Interactive elements stay tilted at rest and straighten or lift on hover. Text inside never rotates more than 3°.
- **Tape, stickers, notes**: yellow tape (`rgba(255,216,77,.85)`) pinned over a card corner, dashed-circle "verified!" coin, handwritten note near an object. Maximum two per screen.
- **Grain**: a fractal-noise overlay on page backgrounds only (`--nex-grain-opacity`, `--nex-grain-blend`), `pointer-events: none`, `z-index: var(--nex-z-grain)`. Never on text-heavy reading surfaces inside a modal, never on form fields.

---

## 7. Motion and 3D

### Principles

- Motion explains progress. Climbing, stacking, flipping, stamping: all verbs from the staircase and evidence story.
- Energetic but not noisy: **one entrance sequence, one ambient loop group, and interaction feedback**. Nothing else moves on its own.
- Every animation is skipped under `prefers-reduced-motion` and by the in-app "Reduce motion" setting. The page must be complete and readable with all motion off.

### Tokens and patterns

| Pattern | Duration | Easing | Where |
|---|---|---|---|
| Rise-in (opacity + 28px translate, staggered 130ms) | 800ms | `--nex-ease-rise` | Page headline, paragraphs, cards on load |
| Draw / wipe (clip-path reveal from the inline-start edge) | 900ms | `--nex-ease-draw` | Hand-drawn underlines, loops, stair path |
| Pop (scale 0.4 to 1.14 to 1) | 700ms | `--nex-ease-pop` | Stickers, step shapes on first appearance |
| Hover lift (−6px, scale 1.012) | 300ms | `--nex-ease-pop` | Cards |
| Press (offset shadow collapses 4px to 1px) | 150ms | `--nex-ease-standard` | Buttons |
| 3D flip (rotateY 180°) | 850ms | `--nex-ease-flip` | Skill card to evidence trail |
| Stamp (scale 2.4 to 0.88 to 1) | 450ms | `--nex-ease-pop` | Status chip change, "Booked" |
| Coin spin (rotateY, idle every 7s) | 7s idle, 950ms on tap | custom | Verified coin |
| Ambient float (±8 to 12px) | 5 to 7s, ease-in-out, infinite | | Blobs, stickers. Decorative only |
| Confetti burst | 1.1 to 1.2s | | Verified, Opportunity reached. Max once per user action |

### 3D rules

- Allowed objects: the **verified coin**, **flip cards**, **proof-stack cubes**, **tilt-on-hover cards**, **loop-step turn**. They all express evidence or progress. No decorative 3D.
- Use CSS 3D only (`perspective`, `transform-style: preserve-3d`, `backface-visibility: hidden`). No WebGL in core UI.
- Set `perspective` on the **parent**, never on the 3D element itself. Use individual transform properties (`rotate`, `scale`, `translate`) to compose with inline transforms.
- Do not put `mix-blend-mode` or `filter` on an element that is inside a 3D transformed ancestor (it flattens the context).
- Mouse tilt is capped at `--nex-tilt-max-x/y`. It is disabled on touch devices and under reduced motion.
- Cap on screen at once: 1 coin, 4 cubes, 2 tilting cards.
- Flipped faces: the hidden face must not be focusable. Set `inert` or `aria-hidden` on the face that is facing away, and move focus to the first control of the visible face.

### RTL motion

- Wipes, marching dashes, slides, and progress fills start from the **inline-start** edge: use `--nex-dir` in `calc()` or separate `[dir="rtl"]` keyframes.
- Tilt, shadow x-offset, and parallax x-direction multiply by `--nex-dir`.
- Confetti and ambient float are direction-neutral.
- The climber on the staircase moves along the mirrored staircase in RTL (the stairs are flipped, the climb still goes up and toward the reading direction).

### Performance

- Animate only `transform`, `opacity`, `translate`, `rotate`, `scale`, `clip-path`, `filter` (not on 3D). No layout-property animation.
- Throttle mouse-move tilt to 1 update per animation frame; round values to one decimal.
- No more than 12 simultaneous infinite animations on a screen. Pause ambient loops when the tab is hidden or the element is off-screen.

---

## 8. Components

Every component ships in 6 states (default, hover, active/pressed, focus-visible, disabled, loading) and 2 directions (LTR, RTL) and 2 themes. If you build a component, show all 24 combinations in the design-system page or Storybook before shipping.

### Button
- **Primary**: ink fill (`--nex-color-surface-ink`), cream text (`--nex-color-text-on-ink`), pill, 700 weight, `min-height: 52px` (hero) or 46px (inline), pink hard shadow `--nex-shadow-md`.
- Hover: translate `(-2px, -2px)` in LTR (mirrored by `--nex-dir`), shadow grows to 6px. Active: translate `(2px, 2px)`, shadow 1px.
- **Secondary**: transparent, `2.5px` line border, pill. Toggled state fills with ink.
- **Link-style**: Handwritten label plus a hand-drawn arrow. The arrow **mirrors in RTL** and nudges 8px toward the reading direction on hover.
- Loading: replace label with three bouncing dots, keep width fixed, `aria-busy="true"`.
- Icon-only buttons need an accessible name and a 44px target.

### Chip / status badge
- Pill, 2px line border, tilt −2° (mirrored), 13.5px 700. Colors by state: Open and In progress (surface), In review (`--nex-color-surface-pink-soft` fill, ink text, 8.8:1; never solid pink behind small text), Verified (ink fill, cream text).
- A status change plays the **stamp** animation once.
- Always pairs with a dot-stepper (4 dots). Never rely on color alone.

### Loop step (Potential / Practice / Proof / Opportunity)
- Blob shape (rotating blob radii 1 to 4), 150×96px desktop, tilt alternating, caption below in 14px.
- Colors in order: sun, pink, ink, surface-with-border. The fourth carries a small sun dot at its top inline-end corner (mirrors).
- It is a **toggle button** (`aria-pressed`). Selected: scale 1.14, `--nex-shadow-blob`, turns 360° around the Y axis.
- Steps are numbered in handwriting (Latin digits in both languages, see section 11).
- In RTL the order of steps **reverses visually** (Potential at the right). DOM order stays Potential first. Do not reorder in the DOM.
- The dotted path between steps is mirrored with the steps.

### Skill card with confidence stars
- Surface card, yellow tape on the block-start inline-start corner, title 36px 800, a **confidence meter of three stars** (outline 2.2px ink, fill accent). Label text states the level in words ("High confidence" / "ثقة عالية"). Stars are a `radiogroup` of three buttons, not three independent toggles.
- A "Process verified" tag appears only when the evidence includes a reviewer that checked the process, not only the output. It is never decorative.
- **Flip to evidence trail**: back face is ink with cream text. Lists the evidence items (mission, mentor review, company review) with check marks. Items fade in staggered 140ms after the flip starts.
- Never show a progress percentage for skills. Confidence comes from evidence type, recency, and number of reviewers.

### Mission card
- Sun surface, asymmetric alternate corners. Title, brief line (company, due date), status chip with dot-stepper, one primary button whose label depends on the state: Start mission, Submit work, Open mission, Replay mission.
- Tilts toward the pointer by up to `--nex-tilt-max-x/y`; disabled on touch and reduced motion.

### Verified coin
- 118px, dashed ink border, 3D thickness from five stacked discs, front says "verified!" (EN, Caveat) or "موثّق!" (AR, Aref Ruqaa); back shows a check on pink.
- **The coin is awarded only for a real verification.** Never use it as a generic badge.
- Reaching Verified plays confetti once and the fast spin.

### Proof stack
- Four 30px isometric cubes (yellow, pink, ink, cream) that drop in as the user passes Potential, Practice, Proof, Opportunity. Each cube corresponds to **real earned progress**. Do not show cubes that were not earned.
- Idle rotation 12s linear. Pauses when off-screen.

### Mentor row
- Pill-shaped card (34px radius), pink avatar blob with initials, name and role, session line, a toggle button "Book session" / "Booked" (ink fill, check icon when booked), and a speech-bubble tail pointing at the inline-start side (mirrors).
- Initials: 20px 800 ink on the pink blob (large-text rule). Arabic initials use the first letter of the first two name words, with no tracking.

### Inputs
- Text field: 2px line border, radius `--nex-radius-md`, 52px high, 16px text, label above (never placeholder-only). Helper text 13.5px below. Error: danger border and message with icon, `aria-describedby`.
- **`dir="auto"` on every free-text input** so Arabic and English typed text align correctly. Fields that contain only LTR data (email, URL, phone, password, code, handles) are `dir="ltr"` and `text-align: start` so they sit at the inline-start edge but run left-to-right.
- Leading icons sit at the inline-start edge, trailing actions (clear, show password) at the inline-end edge.
- Checkboxes and radios sit at the inline-start edge of their label. Switches: the knob's "on" position is the inline-end side.
- Select, date picker, and combobox popups open aligned to the inline-start edge and never overflow the viewport in RTL.

### Toast and banner
- Toasts appear at the **inline-end bottom** corner on desktop and bottom-center on mobile. Slide in from the inline-end edge.
- Success, warning, error, info: icon, one sentence, optional single action. Auto-dismiss 6s, pause on hover and focus, never auto-dismiss errors with actions.
- Live region: `role="status"` (polite) for success and info, `role="alert"` for errors.

### Empty, loading, error states
- Empty: handwritten headline (Caveat/Aref Ruqaa), one line explaining what appears here, one primary action. Illustration is a hand-drawn staircase with a missing step.
- Loading: skeleton blocks with a shimmer that travels from the inline-start to inline-end. No spinners over 400ms without a skeleton.
- Error: say what happened and the fix. No blame, no jargon, no error codes in the main line.

### Navigation
- Top bar: logo at inline-start, primary links, language switch, theme switch, account at inline-end. Mobile: bottom tab bar with 4 items (Home, Missions, Proof, Mentors), labels always visible.
- Language switch shows the **target language in its own script**: "العربية" when in English, "English" when in Arabic. It is the one place a label is not translated.
- Breadcrumb separators and back chevrons mirror. The current location is marked with `aria-current="page"`.
- Tabs: the indicator slides from the inline-start; the order of tabs follows the writing direction.

---

## 9. Bilingual and RTL system

### 9.1 Architecture

- The document root carries both attributes: `<html lang="ar" dir="rtl">` or `<html lang="en" dir="ltr">`. Set them server-side from the route locale, never from client JS after hydration (prevents flash and layout shift).
- Locale lives in the URL (`/ar/...`, `/en/...`). Default locale is chosen from the user's saved preference, then `Accept-Language`, then Arabic for Egypt-region traffic, otherwise English. Always offer the switch.
- `--nex-dir` is `1` or `-1` and derives from `dir`. Use it only where a logical property does not exist (see 9.3).
- Language switching preserves the current page, scroll position, and form content.

### 9.2 Logical properties: mandatory mapping

| Never | Always |
|---|---|
| `margin-left/right` | `margin-inline-start/end` |
| `padding-left/right` | `padding-inline-start/end` |
| `left` / `right` | `inset-inline-start` / `inset-inline-end` |
| `top` / `bottom` | `inset-block-start` / `inset-block-end` (when direction-independent, `top`/`bottom` are fine) |
| `text-align: left/right` | `text-align: start/end` |
| `float: left/right` | `float: inline-start/inline-end` or flex/grid |
| `border-left/right` | `border-inline-start/end` |
| `border-top-left-radius` etc. | `border-start-start-radius`, `border-start-end-radius`, `border-end-end-radius`, `border-end-start-radius` |
| `width/height` for flow-relative sizing | `inline-size` / `block-size` (optional) |
| `transform: translateX(10px)` for "forward" | `translate: calc(10px * var(--nex-dir)) 0` |
| `rotate(-3deg)` for a tilt | `rotate: calc(-3deg * var(--nex-dir))` |

Tailwind equivalents: `ms-*`, `me-*`, `ps-*`, `pe-*`, `start-*`, `end-*`, `text-start`, `text-end`, `border-s`, `border-e`, `rounded-s-*`, `rounded-e-*`, `rounded-ss-*`, `rounded-se-*`, `rounded-es-*`, `rounded-ee-*`, and the `rtl:` / `ltr:` variants for the few exceptions. Lint rule: ban `ml-`, `mr-`, `pl-`, `pr-`, `left-`, `right-`, `text-left`, `text-right`, `border-l`, `border-r`, `rounded-l`, `rounded-r` in `src/**`.

### 9.3 What mirrors, what does not

**Mirrors in RTL**
- Layout flow, grids, flex rows, the order of nav items, steps, tabs, and breadcrumbs.
- Directional icons: arrows, chevrons, back/forward, "next step", reply, send, undo/redo, external-link arrow, list indentation, sort arrows, a progress bar that fills from start, sliders, carousels (scroll direction and arrow keys), the speech-bubble tail, the stair illustration, the hand-drawn arrow.
- Sticker tilt, hard shadows, tape angle (through `--nex-dir`).
- Time-based charts: the time axis runs right-to-left in RTL. Values and y-axis labels keep their numeric order (see 9.7).
- Wipes, shimmer, marching dashes, slide-ins.

**Does NOT mirror**
- The logo and wordmark. The Latin word `NEX`.
- Non-directional icons: check, plus, close, search (the handle position follows convention: mirror the magnifier so the handle points the same way as text flow; if the icon set has no mirrored version, keep it as is), clock, calendar, heart, star, bell, settings, user, lock, eye, info, warning, trash, download, upload.
- **Media controls**: play, pause, rewind, forward, timeline scrub keep the LTR convention. Wrap the player UI in `dir="ltr"`.
- Phone numbers, emails, URLs, file paths, code, hashes, IDs, hex colors, timestamps in ISO format: always `dir="ltr"` islands.
- Rating stars fill order: filled from the inline-start in both directions, so the first star is on the right in Arabic (it is the "first").
- Images, photos, avatars, and screenshots.
- Maps and any real-world geography.
- Brand third-party marks (Google, GitHub, LinkedIn, and so on).
- Numerals themselves (the digits). Digit **groups** inside a mixed sentence follow Unicode bidi.

**Each directional icon is a named variant.** Icon components take `mirrorInRtl` as a prop (default `false`), and the icon registry marks which icons set it to `true`. Do not use CSS `scaleX(-1)` on arbitrary icons.

### 9.4 Bidirectional text (bidi)

- Wrap **user-generated or unknown-direction text** in `<bdi>` (names, project titles, company names, comments) or give the element `dir="auto"`.
- A Latin term inside an Arabic sentence (or the reverse) needs no markup if it is a word. A term with punctuation, numbers, or a trailing symbol (`React.js`, `C++`, `Next.js 14`, `50%`) gets `<bdi>` or `unicode-bidi: isolate` to keep the punctuation in the right place.
- Never concatenate strings in code to build a sentence that mixes languages. Use ICU placeholders and let the translator move them. Wrap interpolated Latin values in `<bdi>` in the rich-text tag map.
- Punctuation: Arabic uses `،` (comma), `؛` (semicolon), `؟` (question mark). Use these in Arabic copy. Do not swap in Latin `,` `;` `?`. Full stops stay `.`.
- Quotation marks: use `«» ` in Arabic. In Latin, use `" "`.
- Parentheses and brackets are mirrored by the Unicode bidi algorithm automatically. Do not hand-swap them.
- Test string for bidi QA: `أنا أتعلم React.js و Next.js 14 (الإصدار 14) مع NEX!`

### 9.5 Numbers, dates, currency, units

- **Digits**: Western Arabic numerals (0 1 2 3) are the default in Arabic UI, because that is the common digital convention in Egypt. Eastern Arabic-Indic (٠ ١ ٢ ٣) is a **user preference** (`numerals: latn | arab`). All formatting goes through `Intl` with an explicit numbering system, never ad-hoc `.toString()`.
  - `new Intl.NumberFormat('ar-EG-u-nu-latn')` or `'ar-EG-u-nu-arab'` according to preference.
- IDs, codes, and counters inside forms stay `latn` regardless of the preference.
- **Dates**: Gregorian by default (`Intl.DateTimeFormat('ar-EG-u-ca-gregory-nu-latn')`). Weeks start on **Saturday** for `ar-EG` (use `Intl.Locale.prototype.weekInfo` or the locale data, do not hard-code Sunday or Monday).
- **Time**: 12-hour with the Arabic markers "ص" and "م" in Arabic, 24-hour optional. Time zone shown for live sessions: Cairo (EET/EEST) by default; always show the user's local zone when different.
- **Currency**: EGP is the default. Format with `Intl.NumberFormat(locale, { style: 'currency', currency: 'EGP' })`. Do not place the symbol manually. Prices in Arabic are rendered by Intl; verify the symbol order visually.
- **Units and counts**: pluralize with ICU, not with `if (n === 1)`. Arabic has six plural categories: zero, one, two, few, many, other. Every countable message needs all six in `ar`. Example: `{count, plural, zero {لا جلسات} one {جلسة} two {جلستان} few {# جلسات} many {# جلسة} other {# جلسة}}`.
- Lists: use `Intl.ListFormat` (the Arabic "و" conjunction attaches to the next word).
- Relative time: `Intl.RelativeTimeFormat`.
- Sorting names: `Intl.Collator('ar')`, never default string comparison.
- Search: normalize Arabic before matching. Strip tashkeel and tatweel; unify `أ إ آ ا`, `ى ي`, `ة ه` for search only (not for display); fold Eastern and Western digits.

### 9.6 Layout patterns in RTL

- **Forms**: labels above fields, aligned to the inline-start. Multi-column forms flip columns. Required-asterisk sits after the label text (visually at the inline-end of the label).
- **Tables**: first column sits at the inline-start (right in RTL). Numeric columns right-align in LTR and **also align to the inline-end** in RTL (left side), unless they hold LTR-only data, in which case use `dir="ltr"` on the cell and `text-align: end`. Sticky columns stick to `inset-inline-start`.
- **Sidebars**: at the inline-start edge. Drawers slide from the inline-start edge. Bottom sheets are unchanged.
- **Cards in rows**: DOM order = reading order. Do not reverse DOM order to simulate RTL.
- **Carousels**: swipe direction, scroll snap, arrow-key mapping (`ArrowLeft` goes to the next item in RTL), and the Previous/Next button positions all flip.
- **Progress and sliders**: fill from the inline-start. Slider value increases toward the inline-end.
- **Stepper / loop**: step 1 is at the inline-start edge. The connector line mirrors.
- **Dropdown menus**: anchored to the inline-end of the trigger for trailing actions.
- **Tooltips and popovers**: position with `inline-start`/`inline-end` placement names (Floating UI: `start`, `end`), not `left`/`right`.
- **Keyboard**: arrow keys follow visual direction in RTL for horizontal widgets (tabs, radios in a row, carousels, sliders, menubars). Vertical arrow behavior is unchanged. Do not remap Home/End.
- **Scroll position**: `scrollLeft` is negative in RTL in modern browsers. Use `scrollIntoView({ inline: 'nearest' })` and logical scroll APIs instead of reading `scrollLeft`.

### 9.7 Charts and data visualization

- Time axis runs in the reading direction (right-to-left in RTL). Value axis (y) sits at the inline-start of the chart in LTR and at the right in RTL.
- Legends and tooltips use logical placement. Category order follows reading order.
- Axis labels: use `Intl` formatting; digits follow the numerals preference.
- Chart text uses `--nex-color-text`; marks use primitive palette colors defined for charts; never rely on color alone (add pattern, label, or marker shape).
- Progress rings and gauges start at the top and sweep in the reading direction (clockwise in LTR, counter-clockwise in RTL).

### 9.8 Illustration and imagery

- Illustrations that imply direction (stairs, arrows, walking people, "next") are mirrored in RTL with `[dir="rtl"] .flip-rtl { scale: -1 1; }`. Illustrations containing **text** are never mirrored; export an Arabic version instead.
- Photos with visible text, signs, or logos are never mirrored.
- Provide Arabic-language screenshots in help content and onboarding.

### 9.9 Content and translation workflow

- Write Arabic natively. Do not machine-translate and ship. Machine drafts require review by a native speaker before release.
- Register: clear, modern, friendly Arabic that Egyptian students read comfortably. Not stiff classical, not colloquial slang. Keep sentences short.
- Gender: address the user with gender-neutral phrasing when possible (noun forms, passive, imperative with plural-neutral verbs). If a gendered form is unavoidable, the user profile stores an optional `address_form` and copy keys have `_m` / `_f` variants.
- Brand and product terms: `NEX` stays Latin. Technical terms (React, API, GitHub) stay Latin and are not transliterated.
- Text expansion: Arabic is usually 10% to 25% shorter than English by characters but taller in line-height; German-style expansion tests are not needed, but **test every layout with Arabic at +1px size** and with a 40% longer English string.
- Do not embed text in images. Do not use sprites with baked labels.
- Every string has a translator note describing context when it contains a variable or is ambiguous.

#### Proposed core glossary (confirm with a native reviewer before launch)

| English | Arabic (proposed) |
|---|---|
| NEX | NEX |
| Your next step | خطوتك التالية |
| Potential | إمكاناتك |
| Practice | تدريب |
| Proof | إثبات |
| Opportunity | فرصة |
| Mission | مهمة |
| Team mission | مهمة جماعية |
| Mentor | مرشد |
| Career mentor | مرشد مهني |
| Verified | موثّق |
| Process verified | تم توثيق العملية |
| Evidence | دليل (جمع: أدلة) |
| Confidence | مستوى الثقة |
| High / Medium / Low confidence | ثقة عالية / متوسطة / منخفضة |
| Roadmap | خارطة طريق |
| Book session | احجز جلسة |
| Booked | تم الحجز |
| Start your first mission | ابدأ مهمتك الأولى |
| Explore roadmaps | استكشف خرائط الطريق |
| In review | قيد المراجعة |
| Study room | غرفة مذاكرة |

---

## 10. Accessibility

- Target **WCAG 2.2 AA**. Verify contrast with the table in section 3; never invent new pairings.
- **Focus**: every interactive element has a visible `:focus-visible` ring: 3px solid `--nex-color-focus`, 3px offset, never removed. The ring must be visible on all surfaces including pink and sun.
- **Keyboard**: everything works with keyboard only. Visible order equals DOM order. No keyboard traps. Skip link to main content as the first focusable element.
- **Semantics**: use native elements first (`button`, `a`, `input`, `nav`, `main`). Custom widgets follow the WAI-ARIA Authoring Practices (tabs, radiogroup, dialog, combobox).
- **Targets**: 44×44px minimum.
- **Language**: set `lang` on the root and on any inline fragment in the other language (`<span lang="en">React</span>` inside Arabic text) so screen readers switch voices.
- **Names**: icon-only controls have `aria-label` in the current language. Decorative SVG gets `aria-hidden="true"`.
- **Live regions**: toasts and status changes announce politely. The confetti, the coin, and sparkles are `aria-hidden` and never the only signal.
- **Motion**: honor `prefers-reduced-motion` and the app setting. Replace flips with a cross-fade, remove parallax, tilt, ambient loops, and confetti. No flashing more than 3 times per second.
- **Color**: never convey status with color alone. Support Windows forced-colors: borders carry meaning.
- **Zoom**: usable at 200% zoom and 320px width without horizontal scrolling. Text spacing overrides do not break layouts.
- **Forms**: labels, `autocomplete` tokens, error summary linking to fields, `aria-invalid`, `aria-describedby`.
- **Time limits**: none for core flows. Warn before any session timeout.
- **Screen reader test matrix**: NVDA + Firefox, VoiceOver + Safari (macOS and iOS), TalkBack + Chrome, each in Arabic and English.

---

## 11. Iconography

- Style: 2.5px rounded stroke, rounded caps and joins, slightly irregular corners to match the hand-drawn feel. 24px grid; 20 and 32px variants.
- Stroke uses `currentColor`. No filled icons except stars (confidence) and the check inside the coin.
- No emoji as UI icons, status markers, or decoration.
- Directional icons come in `mirrorInRtl` variants (section 9.3). One icon registry; no ad-hoc inline SVGs.
- Digits in the handwritten step markers (1, 2, 3, 4) are always Western digits in Caveat in both languages.

---

## 12. Implementation (Next.js 14 App Router, TypeScript, Tailwind, next-intl)

### Root layout

```tsx
// app/[locale]/layout.tsx
import { notFound } from 'next/navigation';
import { Bricolage_Grotesque, Caveat, Lalezar, Cairo, Aref_Ruqaa } from 'next/font/google';

const bricolage = Bricolage_Grotesque({ subsets: ['latin'], weight: ['500','700','800'], variable: '--font-bricolage', display: 'swap' });
const cairo     = Cairo({ subsets: ['arabic','latin'], weight: ['500','700'], variable: '--font-cairo', display: 'swap' });
const lalezar   = Lalezar({ subsets: ['arabic','latin'], weight: '400', variable: '--font-lalezar', display: 'swap' });
const caveat    = Caveat({ subsets: ['latin'], weight: ['700'], variable: '--font-caveat', display: 'swap' });
const ruqaa     = Aref_Ruqaa({ subsets: ['arabic','latin'], weight: ['700'], variable: '--font-ruqaa', display: 'swap' });

const LOCALES = ['ar', 'en'] as const;

export default function RootLayout({ children, params: { locale } }) {
  if (!LOCALES.includes(locale)) notFound();
  const dir = locale === 'ar' ? 'rtl' : 'ltr';
  return (
    <html lang={locale} dir={dir}
      className={`${bricolage.variable} ${cairo.variable} ${lalezar.variable} ${caveat.variable} ${ruqaa.variable}`}
      suppressHydrationWarning>
      <body>{children}</body>
    </html>
  );
}
```

Map the `next/font` variables onto the token font stacks in `tokens.css` (`--nex-font-sans: var(--font-bricolage), var(--font-cairo), ...`) during integration. Preload only the weights actually used. `display: swap` plus a size-adjusted fallback to avoid layout shift.

### Tailwind (v3.4) preset

```js
// tailwind.preset.js — maps tokens to utilities. Colors are semantic only.
module.exports = {
  darkMode: ['class', '[data-theme="dark"]'],
  theme: {
    extend: {
      colors: {
        bg: 'var(--nex-color-bg)',
        surface: 'var(--nex-color-surface)',
        sunken: 'var(--nex-color-surface-sunken)',
        ink: 'var(--nex-color-surface-ink)',
        sun: 'var(--nex-color-surface-sun)',
        text: 'var(--nex-color-text)',
        muted: 'var(--nex-color-text-muted)',
        line: 'var(--nex-color-line)',
        accent: 'var(--nex-color-accent)',
        'accent-text': 'var(--nex-color-text-accent)',
        success: 'var(--nex-color-success)',
        danger: 'var(--nex-color-danger)',
        focus: 'var(--nex-color-focus)',
      },
      fontFamily: { sans: 'var(--nex-font-sans)', hand: 'var(--nex-font-hand)', mono: 'var(--nex-font-mono)' },
      spacing: { 1: 'var(--nex-space-1)', 2: 'var(--nex-space-2)', 3: 'var(--nex-space-3)', 4: 'var(--nex-space-4)',
                 6: 'var(--nex-space-6)', 8: 'var(--nex-space-8)', 12: 'var(--nex-space-12)', 16: 'var(--nex-space-16)' },
      borderRadius: { pill: 'var(--nex-radius-pill)', md: 'var(--nex-radius-md)', lg: 'var(--nex-radius-lg)' },
      boxShadow: { pop: 'var(--nex-shadow-md)', blob: 'var(--nex-shadow-blob)' },
      transitionTimingFunction: { pop: 'var(--nex-ease-pop)', rise: 'var(--nex-ease-rise)' },
    },
  },
};
```

Disable Tailwind's default palette (`theme.colors` replaced) so unapproved colors cannot compile.

### Component conventions

- Components live in `components/ui/`. One folder per component: `Button/`, `Chip/`, `SkillCard/`, `MissionCard/`, `LoopStep/`, `ProofStack/`, `VerifiedCoin/`, `MentorRow/`, `Field/`, `Toast/`.
- Props never accept `left` or `right`. Use `start` / `end`.
- Each component has: unit tests, an a11y test (axe), a visual test in LTR-light, LTR-dark, RTL-light, RTL-dark.
- Animation primitives live in `lib/motion/` (rise, wipe, pop, flip, tilt hook). A `useReducedMotion()` hook combines the media query and the app setting; every primitive reads it.
- Mouse tilt hook: one `requestAnimationFrame`-throttled handler per element; reads `getBoundingClientRect` on enter, not on every move.
- Keep 3D objects in client components (`'use client'`); everything else stays server-rendered.
- Theme: `data-theme` on `<html>` set before paint (inline script), stored in a cookie (not only localStorage) so the server can render the right theme.

### i18n (next-intl)

- Messages in `messages/en.json` and `messages/ar.json`, ICU format, namespaced by feature.
- CI fails when a key exists in one file and not the other, when an Arabic plural message lacks any of the six categories, or when a message contains hard-coded left/right words ("on the left").
- Use `useFormatter()` for numbers, dates, lists, and relative time. Pass the numbering system according to the user's preference.
- Rich text tags: `<b>`, `<bdi>`, `<link>`; never HTML strings.
- Pseudo-locale (`en-XA`) for expansion tests, and an RTL pseudo-locale to test mirroring on English content.

### Linting and CI gates

1. ESLint rule: ban physical-direction Tailwind classes and CSS properties (see 9.2).
2. Stylelint: `liberty/use-logical-spec` or equivalent; ban raw hex/rgb outside `tokens.css` and chart/illustration folders.
3. `eslint-plugin-jsx-a11y` and axe in component tests.
4. Visual regression on the four matrices (LTR/RTL × light/dark) at 360px, 768px, 1280px.
5. Bundle budget: fonts ≤ 5 files in the critical path; JS for the landing page ≤ 150KB gzipped.
6. Lighthouse: Accessibility ≥ 95, Performance ≥ 90 on mobile for landing and dashboard.

---

## 13. Checklists

### Definition of done for any UI change

- [ ] Uses only `--nex-*` semantic tokens (or the Tailwind preset).
- [ ] Verified in LTR/light, LTR/dark, RTL/light, RTL/dark.
- [ ] No physical-direction CSS or Tailwind classes.
- [ ] Directional icons mirror; logo, check, media controls, and LTR data islands do not.
- [ ] All text from the i18n catalog; plurals for all six Arabic categories.
- [ ] Arabic text has `letter-spacing: 0`, no italics, no uppercase, correct line-height.
- [ ] Mixed-direction strings tested with the bidi test string.
- [ ] Focus visible, keyboard works, targets ≥ 44px.
- [ ] Reduced-motion variant exists; page complete with motion off.
- [ ] Contrast checked against section 3; nothing pink-on-paper as text.
- [ ] Empty, loading, and error states designed in both languages.
- [ ] No hard-coded dates, numbers, or currency formats.

### RTL QA script (5 minutes per screen)

1. Switch to Arabic. Reload. No layout flash, correct `dir`.
2. Walk the page with Tab. Order follows right-to-left reading.
3. Check every arrow, chevron, and progress indicator points the right way.
4. Type Arabic, English, and mixed text into each field; check alignment and caret.
5. Paste an email, URL, and phone number; confirm LTR rendering at the inline-start edge.
6. Resize to 360px; no clipped text, no horizontal scroll.
7. Toggle dark; repeat steps 3 and 6.
8. Turn on reduced motion; the screen is complete.
9. Switch numerals to Eastern Arabic-Indic; verify counters, dates, prices.
10. Screen reader pass in Arabic (VoiceOver or TalkBack): names, language switches, status announcements.

---

## 14. Anti-patterns (do not do these)

- Gradients, glass blur, soft drop shadows, neon glow, purple-blue hero washes.
- Black or grey text; pure white or pure black backgrounds.
- Pink text on paper; small text on pink.
- Handwritten fonts for buttons, nav, forms, or long text.
- Emoji as icons or section markers.
- Mirroring the logo, the Latin `NEX`, media controls, or LTR data.
- `scaleX(-1)` on the whole page or on a whole component tree to fake RTL.
- Reversing DOM order for RTL.
- Letter-spacing, uppercase, or italics on Arabic.
- Progress percentages for skills. Fake "verified" marks. Confetti for non-events.
- Stacking more than one hero moment on a screen.
- Skipping the Arabic design pass because "it just mirrors".
- Hard-coded `n === 1` pluralization. Building sentences by concatenation.
- Animating layout properties (`width`, `height`, `top`, `left`) or running more than 12 infinite animations.
- Centered everything. Use the asymmetry of the layout (offset headlines, tilted cards, overlap).

---

## 15. Open decisions (owner: product/design; do not invent answers)

1. Final Arabic glossary: native review needed for the proposed table in 9.9.
2. Default numerals preference for new Arabic users: currently Western digits; confirm with research.
3. Gendered address in Arabic copy: neutral phrasing vs per-user form.
4. Whether mentors' and companies' dashboards use the same Spark skin or a calmer "work mode" variant.
5. Final logo lockup for app icon and favicon (the blob-and-stairs mark simplified to one color).
6. Illustration set and onboarding artwork (staircase variants, Arabic-labeled versions).
7. Sound design for the verified moment (currently none).

---

*Change log: 1.0.0 — first release: Spark tokens, bilingual RTL system, component rules, implementation guide.*

