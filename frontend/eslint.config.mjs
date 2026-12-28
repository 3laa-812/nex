import { defineConfig, globalIgnores } from "eslint/config";
import nextVitals from "eslint-config-next/core-web-vitals";
import nextTs from "eslint-config-next/typescript";

// DESIGN.md §9.2 / §12: logical properties only, tokens only.
const PHYSICAL =
  "(^|\\s)(-?(ml|mr|pl|pr|left|right|scroll-ml|scroll-mr|scroll-pl|scroll-pr)-\\S+|text-(left|right)|border-[lr](-\\S+)?|rounded-[lr](-\\S+)?|rounded-(tl|tr|bl|br)(-\\S+)?|float-(left|right))(?=\\s|$)";
const RAW_COLOR = "(^|\\s)\\S*-\\[(#|rgb|hsl|oklch)";
// The theme defines only regular, bold and black; other weights emit no CSS.
const DEAD_WEIGHT = "(^|\\s)font-(thin|extralight|light|medium|semibold|extrabold)(?=\\s|$)";

// Screens use the scale, not one-off values: `w-[13px]` or `[rotate:3deg]`.
const ARBITRARY = "(^|\\s)(\\S+-\\[|\\[[a-z-]+:)";

const classRule = (pattern, message) => [
  { selector: `Literal[value=/${pattern}/]`, message },
  { selector: `TemplateElement[value.raw=/${pattern}/]`, message },
];

const everywhere = [
  ...classRule(
    PHYSICAL,
    "Use logical Tailwind classes (ms-/me-/ps-/pe-/start-/end-/text-start/border-s/rounded-s…). See DESIGN.md §9.2.",
  ),
  ...classRule(DEAD_WEIGHT, "Unknown font weight. Use font-regular, font-bold or font-black."),
  ...classRule(RAW_COLOR, "No raw colors in classes. Use a semantic token (bg-surface, text-muted, …). See DESIGN.md §2."),
];

// Screens are built only from @/shared/ui (frontend/AGENTS.md).
const inScreens = [
  ...everywhere,
  ...classRule(ARBITRARY, "No arbitrary values in screens. Add a token or a shared/ui variant."),
  {
    selector: "JSXOpeningElement[name.name=/^(button|input|select|textarea|table)$/]",
    message: "Use the @/shared/ui component. If it is missing, add it there first.",
  },
  {
    selector: "JSXAttribute[name.name='style']",
    message: "No inline styles in screens. Use a shared/ui component or prop.",
  },
];

/** app → features → entities → shared, never upward. */
const layer = (dir, above) => ({
  files: [`src/${dir}/**/*.{ts,tsx}`],
  rules: {
    "no-restricted-imports": [
      "error",
      {
        paths: [{ name: "next/link", message: "Use Link from @/shared/i18n/navigation." }],
        patterns: above.length
          ? [{ group: above.map((l) => `@/${l}/**`), message: `${dir} must not import from a higher layer.` }]
          : [],
      },
    ],
  },
});

const designSystemRules = [
  { files: ["src/**/*.{ts,tsx}"], rules: { "no-restricted-syntax": ["error", ...everywhere] } },
  {
    files: ["src/{app,features,entities}/**/*.tsx"],
    ignores: ["**/*.test.tsx"],
    rules: { "no-restricted-syntax": ["error", ...inScreens] },
  },
  layer("app", []),
  layer("features", ["app"]),
  layer("entities", ["app", "features"]),
  layer("shared", ["app", "features", "entities"]),
];

const eslintConfig = defineConfig([
  ...nextVitals,
  ...nextTs,
  ...designSystemRules,
  globalIgnores([".next/**", "out/**", "build/**", "next-env.d.ts", "src/shared/api/schema.d.ts"]),
]);

export default eslintConfig;
